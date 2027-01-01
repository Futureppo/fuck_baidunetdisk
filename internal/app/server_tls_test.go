//go:build darwin || linux

package app

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/net/http2"
)

func TestLimitPoolWrapTLSNegotiatesHTTP2(t *testing.T) {
	caCert, caKey, caPEM, _, err := ensureCAAt(filepath.Join(t.TempDir(), "ca.pem"))
	if err != nil {
		t.Fatalf("ensureCAAt: %v", err)
	}
	leaf, err := makeLeafCert(caCert, caKey)
	if err != nil {
		t.Fatalf("makeLeafCert: %v", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	pool := NewLimitPool(maxConcurrentConns)
	defer pool.CloseAll()

	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{leaf},
		MinVersion:   tls.VersionTLS12,
		NextProtos:   []string{"h2", "http/1.1"},
	}
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		}),
		TLSConfig:         tlsCfg,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}
	if err := http2.ConfigureServer(srv, &http2.Server{MaxConcurrentStreams: 128}); err != nil {
		t.Fatalf("http2.ConfigureServer: %v", err)
	}
	go func() { _ = srv.Serve(pool.WrapTLS(ln, tlsCfg)) }()
	defer srv.Close()
	defer ln.Close()

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		t.Fatal("failed to parse CA certificate")
	}
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			RootCAs:    roots,
			ServerName: clientHost,
			MinVersion: tls.VersionTLS12,
		},
		ForceAttemptHTTP2: true,
	}
	defer transport.CloseIdleConnections()

	client := &http.Client{Transport: transport, Timeout: 10 * time.Second}
	resp, err := client.Get("https://" + ln.Addr().String() + "/")
	if err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.ProtoMajor != 2 {
		t.Fatalf("ProtoMajor = %d, want 2", resp.ProtoMajor)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}
