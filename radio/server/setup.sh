#!/usr/bin/env bash
# Gypsi Vibe Radio – instalace na linuxový server (Ubuntu 22.04/24.04, ARM64 i x86_64).
# Spouští se jednou jako root:  sudo bash setup.sh <heslo-k-panelu>
# Výsledek: rádio běží jako služba (startuje samo po restartu serveru),
# ovládací panel je na https://<IP-s-pomlckami>.sslip.io (HTTPS přes Caddy + heslo).
set -euo pipefail
PASS="${1:?Zadej heslo k panelu: sudo bash setup.sh MOJEHESLO}"
HERE="$(cd "$(dirname "$0")" && pwd)"
APP=/opt/gypsivibe-radio
USR=radio

apt-get update -y
DEBIAN_FRONTEND=noninteractive apt-get install -y ffmpeg curl debian-keyring debian-archive-keyring apt-transport-https iptables-persistent

# Caddy (oficiální repozitář)
if ! command -v caddy >/dev/null; then
  curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
  curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' > /etc/apt/sources.list.d/caddy-stable.list
  apt-get update -y && apt-get install -y caddy
fi

id -u $USR >/dev/null 2>&1 || useradd --system --create-home --home-dir /home/$USR --shell /usr/sbin/nologin $USR
mkdir -p $APP /home/$USR/hudba /home/$USR/jingly
ARCH=$(uname -m); case "$ARCH" in aarch64|arm64) BIN=GypsiVibeRadio-linux-arm64;; *) BIN=GypsiVibeRadio-linux-amd64;; esac
install -m 755 "$HERE/$BIN" $APP/GypsiVibeRadio
rm -rf $APP/assets && cp -r "$HERE/assets" $APP/assets
chown -R $USR:$USR /home/$USR

install -m 644 "$HERE/gypsivibe-radio.service" /etc/systemd/system/gypsivibe-radio.service
systemctl daemon-reload
systemctl enable --now gypsivibe-radio

# Panel přes HTTPS s heslem. Adresa z veřejné IP: 1.2.3.4 -> 1-2-3-4.sslip.io
IP=$(curl -fsS https://api.ipify.org)
HOST="$(echo "$IP" | tr . -).sslip.io"
HASH=$(caddy hash-password --plaintext "$PASS")
sed -e "s|__HOST__|$HOST|" -e "s|__HASH__|$HASH|" "$HERE/Caddyfile" > /etc/caddy/Caddyfile
systemctl restart caddy

# Oracle Ubuntu má v iptables vše zavřené kromě SSH: otevřít 80 a 443.
for p in 80 443; do
  iptables -C INPUT -p tcp --dport $p -j ACCEPT 2>/dev/null || iptables -I INPUT 5 -p tcp --dport $p -j ACCEPT
done
netfilter-persistent save || true

echo
echo "HOTOVO. Panel: https://$HOST  (uživatel: jiri, heslo: to, co jsi zadal)"
echo "Hudbu nahraj do /home/$USR/hudba (podsložky = styly), jingly do /home/$USR/jingly."
