//go:build windows

package app

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMITMConnLifecycleWaitsForHijackedHandler(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	client, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		listener.Close()
		t.Fatal(err)
	}
	serverConn, err := listener.Accept()
	listener.Close()
	if err != nil {
		client.Close()
		t.Fatal(err)
	}
	defer client.Close()
	defer serverConn.Close()
	_ = client.SetDeadline(time.Now().Add(5 * time.Second))

	hijacked := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseHandler := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseHandler()
	handlerErr := make(chan error, 1)
	wrapped, connState, _, done := newMITMConnLifecycle(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			handlerErr <- errors.New("response writer does not implement Hijacker")
			close(hijacked)
			return
		}
		conn, rw, err := hj.Hijack()
		if err != nil {
			handlerErr <- err
			close(hijacked)
			return
		}
		defer conn.Close()
		close(hijacked)
		<-release
		_, err = rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: test\r\n\r\n")
		if err == nil {
			err = rw.Flush()
		}
		handlerErr <- err
	}))

	srv := &http.Server{Handler: wrapped, ConnState: connState}
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.Serve(&oneConnListener{conn: serverConn})
		<-done
		_ = serverConn.Close()
	}()
	defer srv.Close()

	if _, err := io.WriteString(client, "GET / HTTP/1.1\r\nHost: localhost\r\nConnection: Upgrade\r\nUpgrade: test\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-hijacked:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not hijack the connection")
	}
	select {
	case <-done:
		t.Fatal("connection lifecycle finished at StateHijacked while the handler still owned the upgraded connection")
	default:
	}

	releaseHandler()
	select {
	case err := <-handlerErr:
		if err != nil {
			t.Fatalf("upgraded handler write failed after release: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("upgraded handler did not finish")
	}

	reader := bufio.NewReader(client)
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read upgrade response: %v", err)
	}
	if !strings.HasPrefix(line, "HTTP/1.1 101 ") {
		t.Fatalf("upgrade response status = %q, want HTTP/1.1 101", line)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("connection lifecycle did not finish after the hijacked handler returned")
	}
	if err := <-serveErr; err != nil && !errors.Is(err, io.EOF) {
		t.Fatalf("Serve() = %v, want nil or EOF", err)
	}
}
