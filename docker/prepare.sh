#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "$0")/.."
umask 077
url=https://pkg-ant.baidu.com/issue/netdisk/LinuxGuanjia/8.9.7/baidunetdisk_8.9.7_amd64.deb
sha=6c0a5df4fe90f7f1aa5e07e9a7044e3e4d1b6ccaa7beabdc1f7f9cc25fa3b31c
if [[ ! -f docker/baidunetdisk.deb ]]; then
    trap 'rm -f docker/baidunetdisk.deb.part' EXIT
    curl -fL --retry 2 --connect-timeout 20 "$url" -o docker/baidunetdisk.deb.part
    echo "$sha  docker/baidunetdisk.deb.part" | sha256sum -c -
    mv docker/baidunetdisk.deb.part docker/baidunetdisk.deb
fi
echo "$sha  docker/baidunetdisk.deb" | sha256sum -c -
if [[ ! -f docker/.vnc-password ]]; then
    openssl rand -base64 6 > docker/.vnc-password
fi
mkdir -p downloads
printf 'Prepared. VNC password: docker/.vnc-password (keep private).\n'
