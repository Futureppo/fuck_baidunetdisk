# Build the audited source instead of downloading a prebuilt proxy.
FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/fuck_baidunetdisk .

# Extract the proprietary client without executing its package scripts.
# The installer and extraction layer are not part of the final image.
FROM debian:bookworm-slim AS client
ARG CLIENT_SHA256=6c0a5df4fe90f7f1aa5e07e9a7044e3e4d1b6ccaa7beabdc1f7f9cc25fa3b31c
COPY docker/baidunetdisk.deb /tmp/baidunetdisk.deb
RUN echo "${CLIENT_SHA256}  /tmp/baidunetdisk.deb" | sha256sum -c - && \
    dpkg-deb -x /tmp/baidunetdisk.deb /client && \
    test -x /client/opt/baidunetdisk/baidunetdisk

FROM debian:bookworm-slim
ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
      ca-certificates curl libnss3-tools libgtk-3-0 libgtkmm-2.4-1v5 \
      libnss3 libasound2 libxss1 libxtst6 libnotify4 libsecret-1-0 libatomic1 \
      libgbm1 libdrm2 libxkbcommon0 libxcomposite1 libxdamage1 libxfixes3 \
      libxrandr2 libatspi2.0-0 libatk-bridge2.0-0 libcurl4 libgl1 \
      libpulse0 libx11-xcb1 libxcb-dri3-0 libayatana-appindicator3-1 \
      xdg-utils dbus-x11 xauth x11-utils openbox \
      tigervnc-standalone-server tigervnc-tools novnc websockify \
      fonts-wqy-zenhei fonts-liberation procps util-linux && \
    rm -rf /var/lib/apt/lists/*
RUN groupadd -g 1000 netdisk && useradd -m -u 1000 -g 1000 -s /bin/bash netdisk && \
    install -d -o netdisk -g netdisk /downloads /home/netdisk/.config /home/netdisk/.local/share
COPY --from=client /client/opt/baidunetdisk/ /opt/baidunetdisk/
# The GUI can launch even when its native download engine cannot load.
RUN set -eu; for lib in /opt/baidunetdisk/baidunetdisk /opt/baidunetdisk/netdisk_service /opt/baidunetdisk/libkernel.so; do \
      ldd "$lib" > /tmp/ldd-check; \
      if grep -F 'not found' /tmp/ldd-check; then echo "Missing native dependency: $lib" >&2; exit 1; fi; \
    done; rm -f /tmp/ldd-check
COPY --from=build /out/fuck_baidunetdisk /usr/local/bin/fuck_baidunetdisk
COPY docker/entrypoint.sh /usr/local/bin/netdisk-entrypoint
RUN chmod 755 /usr/local/bin/netdisk-entrypoint
ENV LANG=C.UTF-8 DISPLAY=:1 FBN_DOCKER=1
EXPOSE 6080
ENTRYPOINT ["/usr/local/bin/netdisk-entrypoint"]
