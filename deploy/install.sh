#!/bin/sh
# Installs or updates the game on a Linux server with systemd. Run as root:
#   sh install.sh <domain> <version>      for example: sh install.sh example.org v0.1.0
# An update restarts the game and ends all running matches.
set -eu
[ $# -eq 2 ] || { sed -n '2,4p' "$0"; exit 1; }
domain=$1 version=$2
case $(uname -m) in
  x86_64) arch=amd64 ;;
  aarch64) arch=arm64 ;;
  *) echo "Unsupported processor: $(uname -m)" >&2; exit 1 ;;
esac
base=https://github.com/LaGrunge/hoaxial/releases/download/$version
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
for f in "hoaxial-linux-$arch" hoaxial.service SHA256SUMS; do
  curl -fsSL --retry 3 -o "$f" "$base/$f"
done
sha256sum --ignore-missing --strict -c SHA256SUMS
echo "DOMAIN=$domain" > /etc/hoaxial.env
install -m 755 "hoaxial-linux-$arch" /usr/local/bin/hoaxial
install -m 644 hoaxial.service /etc/systemd/system/hoaxial.service
systemctl daemon-reload
systemctl enable hoaxial
systemctl restart hoaxial
sleep 2
systemctl --no-pager --lines=5 status hoaxial
