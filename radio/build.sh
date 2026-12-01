#!/usr/bin/env bash
# Sestaví Windows instalačku Gypsi Vibe Radio (běží na Linuxu).
# Potřeba: go, makensis (balík nsis), unzip, curl.
# Volitelně x86_64-w64-mingw32-windres pro ikonu v .exe (soubor .syso je už v repozitáři).
set -euo pipefail
cd "$(dirname "$0")"

VERSION=$(grep -oP 'appVersion\s*=\s*"\K[^"]+' config.go)
FFMPEG_URL="https://github.com/GyanD/codexffmpeg/releases/download/7.1/ffmpeg-7.1-essentials_build.zip"
B=build
STAGE=$B/stage
rm -rf "$STAGE"; mkdir -p "$STAGE/ffmpeg" "$B/cache"

if command -v x86_64-w64-mingw32-windres >/dev/null; then
  (cd winres && x86_64-w64-mingw32-windres --preprocessor=cat -i app.rc -O coff -o ../rsrc_windows_amd64.syso)
fi

echo "== Go build (Windows) =="
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w" -o "$STAGE/GypsiVibeRadio.exe" .

echo "== ffmpeg pro Windows =="
ZIP=$B/cache/ffmpeg-7.1-essentials.zip
[ -s "$ZIP" ] || curl -fL -o "$ZIP" "$FFMPEG_URL"
rm -rf "$B/cache/ff" && mkdir -p "$B/cache/ff" && unzip -q "$ZIP" -d "$B/cache/ff"
FF=$(find "$B/cache/ff" -maxdepth 1 -type d -name 'ffmpeg-*' | head -1)
cp "$FF/bin/ffmpeg.exe" "$FF/bin/ffprobe.exe" "$STAGE/ffmpeg/"
cp "$FF/LICENSE" "$STAGE/ffmpeg/LICENSE-ffmpeg.txt"
cp "$FF/README.txt" "$STAGE/ffmpeg/README-ffmpeg.txt" 2>/dev/null || true

echo "== assets =="
cp -r assets "$STAGE/assets"
sed 's/$/\r/' NAVOD.md > "$STAGE/README.txt"

echo "== NSIS =="
makensis -V2 -DVERSION="$VERSION" -DSTAGE="$PWD/$STAGE" -DOUTFILE="$PWD/$B/GypsiVibeRadio-Setup-$VERSION.exe" installer/radio.nsi
ls -la "$B"/*.exe
