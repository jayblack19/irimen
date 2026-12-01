#!/usr/bin/env bash
# Sestaví Windows instalačku Gypsi Vibe Shorts (běží na Linuxu).
# Potřeba: go, makensis (balík nsis), unzip, curl.
# Ikona v .exe: rsrc (go install github.com/akavel/rsrc@latest); soubor .syso je už v repozitáři.
set -euo pipefail
cd "$(dirname "$0")"

VERSION=$(grep -oP 'appVersion\s*=\s*"\K[^"]+' config.go)
FFMPEG_URL="https://github.com/GyanD/codexffmpeg/releases/download/7.1/ffmpeg-7.1-essentials_build.zip"
B=build
STAGE=$B/stage
rm -rf "$STAGE"; mkdir -p "$STAGE/ffmpeg" "$B/cache"

RSRC=$(command -v rsrc || echo "$HOME/go/bin/rsrc")
if [ -x "$RSRC" ]; then
  "$RSRC" -arch amd64 -ico assets/ikona.ico -manifest winres/app.manifest -o rsrc_windows_amd64.syso
fi

echo "== Go build (Windows) =="
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w" -o "$STAGE/GypsiVibeShorts.exe" .

echo "== ffmpeg pro Windows =="
ZIP=$B/cache/ffmpeg-7.1-essentials.zip
[ -s "$ZIP" ] || curl -fL -o "$ZIP" "$FFMPEG_URL"
rm -rf "$B/cache/ff" && mkdir -p "$B/cache/ff" && unzip -q "$ZIP" -d "$B/cache/ff"
FF=$(find "$B/cache/ff" -maxdepth 1 -type d -name 'ffmpeg-*' | head -1)
cp "$FF/bin/ffmpeg.exe" "$FF/bin/ffprobe.exe" "$STAGE/ffmpeg/"
cp "$FF/LICENSE" "$STAGE/ffmpeg/LICENSE-ffmpeg.txt"

echo "== assets =="
mkdir -p "$STAGE/assets"
cp -r assets/fonty assets/ikona.ico assets/ikona.png "$STAGE/assets/"
sed 's/$/\r/' NAVOD.md > "$STAGE/README.txt"

echo "== NSIS =="
makensis -V2 -DVERSION="$VERSION" -DSTAGE="$PWD/$STAGE" -DOUTFILE="$PWD/$B/GypsiVibeShorts-Setup-$VERSION.exe" installer/shorts.nsi
ls -la "$B"/*.exe
