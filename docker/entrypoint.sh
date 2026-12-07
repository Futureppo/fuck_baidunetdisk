#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

uid=${LOCAL_UID:-1000}
gid=${LOCAL_GID:-1000}
[[ "$uid" =~ ^[0-9]+$ && "$gid" =~ ^[0-9]+$ && "$uid" != 0 && "$gid" != 0 ]] || {
    echo 'LOCAL_UID and LOCAL_GID must be non-root numeric IDs.' >&2; exit 1;
}
[[ "${RESOLUTION:-1440x900}" =~ ^[0-9]{3,4}x[0-9]{3,4}$ ]] || exit 1
[[ "${FBN_SECONDS:-300}" =~ ^[1-9][0-9]*$ ]] || exit 1
case "${FBN_ACCEPT_RISK:-no}" in yes|no) ;; *) echo 'FBN_ACCEPT_RISK must be yes or no.' >&2; exit 1;; esac

if [[ $(id -g netdisk) != "$gid" ]]; then groupmod -g "$gid" netdisk; fi
if [[ $(id -u netdisk) != "$uid" ]]; then usermod -u "$uid" netdisk; fi
# Only chown container-owned directories. Never recursively chown /downloads.
install -d -m 0700 -o netdisk -g netdisk /home/netdisk/.config /home/netdisk/.local/share /run/netdisk
install -d -m 0700 /run/netdisk-service
install -d -m 1777 /tmp/.X11-unix
# The container owns display :1 exclusively. A stopped Xvnc may leave
# a socket/lock in the writable layer across docker compose restart.
if pgrep -x Xtigervnc >/dev/null; then
    echo 'Xvnc already running; refusing to remove its display socket.' >&2
    exit 1
fi
rm -f /tmp/.X1-lock /tmp/.X11-unix/X1
chown netdisk:netdisk /home/netdisk /home/netdisk/.local
for path in BaiduNetdiskDownload baidunetdiskdownload; do
    ln -sfn /downloads "/home/netdisk/$path"
done

export DISPLAY=:1 XAUTHORITY=/run/netdisk/Xauthority
export XDG_RUNTIME_DIR=/run/netdisk DBUS_SESSION_BUS_ADDRESS=unix:path=/run/netdisk/bus
export SUDO_USER=netdisk HOME=/root USER=root
export FBN_DOCKER=1
xauth -f "$XAUTHORITY" add "$DISPLAY" MIT-MAGIC-COOKIE-1 "$(mcookie)"
chown netdisk:netdisk "$XAUTHORITY"
password=$(cat /run/secrets/vnc_password)
[[ ${#password} == 8 && "$password" != *$'\n'* ]] || { echo 'VNC password must contain exactly 8 characters.' >&2; exit 1; }
printf '%s\n' "$password" | tigervncpasswd -f > /run/netdisk/vnc.pass
unset password
chown netdisk:netdisk /run/netdisk/vnc.pass
chmod 600 /run/netdisk/vnc.pass
runuser -u netdisk -- test -w /downloads || {
    echo 'The downloads directory is not writable by LOCAL_UID/LOCAL_GID.' >&2; exit 1;
}

pids=()
proxy_pid=
cleanup() {
    trap - EXIT INT TERM
    if [[ -n "$proxy_pid" ]]; then
        kill -TERM "$proxy_pid" 2>/dev/null || true
        wait "$proxy_pid" 2>/dev/null || true
    fi
    for pid in "${pids[@]}"; do kill -TERM "$pid" 2>/dev/null || true; done
    for pid in "${pids[@]}"; do wait "$pid" 2>/dev/null || true; done
}
trap cleanup EXIT
trap 'exit 143' TERM
trap 'exit 130' INT
as_user() { runuser -u netdisk -- "$@"; }

as_user Xtigervnc "$DISPLAY" -geometry "${RESOLUTION:-1440x900}" -depth 24 \
    -rfbport 5900 -localhost yes -SecurityTypes VncAuth -PasswordFile /run/netdisk/vnc.pass \
    -nolisten tcp -auth "$XAUTHORITY" > /run/netdisk-service/xvnc.log 2>&1 &
pids+=("$!")
for i in {1..100}; do
    if as_user xdpyinfo >/dev/null 2>&1; then break; fi
    kill -0 "${pids[0]}" 2>/dev/null || { echo 'Xvnc failed; see private log /run/netdisk-service/xvnc.log.' >&2; exit 1; }
    sleep 0.1
done
as_user xdpyinfo >/dev/null
as_user dbus-daemon --session --nofork --address="$DBUS_SESSION_BUS_ADDRESS" > /run/netdisk-service/dbus.log 2>&1 &
pids+=("$!")
for i in {1..50}; do [[ -S /run/netdisk/bus ]] && break; sleep 0.1; done
[[ -S /run/netdisk/bus ]]
as_user openbox > /run/netdisk-service/openbox.log 2>&1 &
pids+=("$!")
as_user websockify --web /usr/share/novnc 0.0.0.0:6080 127.0.0.1:5900 > /run/netdisk-service/websockify.log 2>&1 &
pids+=("$!")

# Keep potentially sensitive request logs in the container only. The upstream
# disclaimer is not bypassed silently: acceleration requires an explicit opt-in.
if [[ "${FBN_ACCEPT_RISK:-no}" == yes ]]; then
    echo 'Acceleration explicitly enabled; read the upstream README disclaimer.'
    /usr/local/bin/fuck_baidunetdisk -seconds "${FBN_SECONDS:-300}" <<< yes > /run/netdisk-service/proxy.log 2>&1 &
    proxy_pid=$!
    echo 'Proxy and desktop starting. Private proxy log: /run/netdisk-service/proxy.log'
    wait -n "$proxy_pid" "${pids[@]}"
else
    echo 'Direct mode (no CA or interception). Set FBN_ACCEPT_RISK=yes only after reading the disclaimer.'
    as_user /opt/baidunetdisk/baidunetdisk --no-sandbox > /run/netdisk-service/client.log 2>&1 &
    pids+=("$!")
    wait -n "${pids[@]}"
fi
