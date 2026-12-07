# Docker (isolated Linux desktop)

This optional deployment keeps the official Baidu Netdisk desktop client, the proxy, its CA and its modified hosts file inside a single Linux container. It does **not** make interception safe for the Baidu account, and the upstream disclaimer and noncommercial license still apply.

## Quick start (Linux/amd64)

Requirements: Docker Engine, Docker Compose, curl, openssl and a browser. No host X11/Wayland socket, host networking, privileged container or system CA installation is required.

```sh
./docker/prepare.sh
docker compose build
docker compose up -d
```

Open [http://127.0.0.1:16080/vnc.html](http://127.0.0.1:16080/vnc.html), click **Connect**, and enter the private VNC password from `docker/.vnc-password`. The client initially runs in ordinary direct mode, with no interception. Choose `/downloads` (or the default download symlink) explicitly as the download directory. Files downloaded elsewhere in the container, including directly into `/home/netdisk`, are not part of the persistent download mount. Do not recreate the container while such a transfer is active; copy completed files to the mounted directory first.

Read the full [upstream disclaimer](../README.md#disclaimer). To explicitly enable the proxy in the isolated container:

```sh
FBN_ACCEPT_RISK=yes docker compose up -d --force-recreate
```

The program still prints its disclaimer to its private log; the opt-in environment variable supplies its required affirmative input. The Linux client must use **No proxy** in its own settings. For repeated use, set `FBN_ACCEPT_RISK=yes` in your private local `.env` only if you accept those risks. To disable again:

```sh
FBN_ACCEPT_RISK=no docker compose up -d --force-recreate
```

## Options

| Environment variable | Default | Description |
| --- | --- | --- |
| `FBN_ACCEPT_RISK` | `no` | Explicit opt-in; otherwise only the official client runs |
| `FBN_SECONDS` | `300` | Duration passed to the existing proxy |
| `FBN_WEB_PORT` | `16080` | Host loopback HTTP port |
| `FBN_DOWNLOAD_DIR` | `./downloads` | Dedicated existing host download directory |
| `LOCAL_UID` / `LOCAL_GID` | `1000` / `1000` | Match ownership of your host download directory |
| `RESOLUTION` | `1440x900` | Virtual desktop resolution |

The image builds the Go program from the checkout and extracts the official amd64 Netdisk 8.9.7 Debian package downloaded from Baidu's distribution domain. The default SHA-256 is pinned and matches the AUR package metadata. The hash is not a vendor signature. No package maintainer scripts are executed, and the installer is not committed or included in the final image. The proprietary Baidu client is not covered by this project's license; build locally rather than redistributing the resulting image.

## Isolation and cleanup

- The HTTP interface binds to host loopback only; VNC itself binds to container loopback and requires a random password. Do not expose it on a public interface. VNC authentication is legacy and limited to eight characters; this is designed for local access, not an Internet-facing service.
- The GUI runs as a non-root user. The proxy uses root within the container for its existing hosts, CA, client process and privileged-port operations. Explicit capabilities are limited to those required; SYS_PTRACE is needed for process discovery across container UIDs. It is not a privileged container, and host PID, network and IPC namespaces are not shared.
- Only a dedicated downloads directory is shared with the host. Login state is held in two Docker named volumes; do not share these volumes, the VNC password or the private proxy log. The host HOME, host CA store, Docker socket and desktop sockets must not be mounted.
- Docker creates a per-container bind mount for /etc/hosts. Atomic rename fails with EBUSY, so the existing hosts journal and backup are kept but a verified in-place write is allowed only with `FBN_DOCKER=1`, `/.dockerenv`, and an actual /etc/hosts mount. All other installations keep atomic replacement.
- Container isolation is not a VM; outbound networking is still permitted and host/LAN services may be reachable. Keep downloaded files untrusted and do not place sensitive host files in the download mount.
- Potentially sensitive logs are kept in a root-only, bounded tmpfs rather than sent to Docker's standard log driver or persisted to disk. If troubleshooting is needed, inspect `/run/netdisk-service/` in the container while it runs; redact before sharing.
- Stop with `docker compose down`. This removes the container CA, private key, hosts modifications and transient logs while keeping downloaded files and login volumes. `docker compose down -v` also deletes the named login/profile volumes. Do not delete the download directory unless you intend to delete its files.

## Troubleshooting

```sh
docker compose ps
docker compose logs --tail=50 netdisk
docker compose exec netdisk ls -l /run/netdisk-service/
```

Do not publish unredacted `proxy.log` or `client.log`. Rebuild after changing source. The upstream Linux client disables the Electron sandbox; the Compose configuration adds isolation at the container boundary, but does not restore the browser sandbox.
