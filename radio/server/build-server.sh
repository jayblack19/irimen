#!/usr/bin/env bash
# Sestaví balíček pro linuxový server: build/gypsivibe-radio-server.tar.gz
set -euo pipefail
cd "$(dirname "$0")/.."
OUT=build/server-kit
rm -rf "$OUT" && mkdir -p "$OUT"
for a in arm64 amd64; do
  GOOS=linux GOARCH=$a CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$OUT/GypsiVibeRadio-linux-$a" .
done
cp -r assets "$OUT/assets"
cp server/setup.sh server/gypsivibe-radio.service server/Caddyfile "$OUT/"
tar -C build -czf build/gypsivibe-radio-server.tar.gz server-kit
ls -la build/gypsivibe-radio-server.tar.gz
