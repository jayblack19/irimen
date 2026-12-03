# Gypsi Vibe Uploader

Nahraje velké video (i stovky MB) do YouTube Studia kanálu Gypsi Vibe bez ručního
výběru souboru. Video skončí ve Studiu jako soukromý koncept; popis, titulky,
náhled a naplánování pak doplní Claude jako dřív.

Používá vlastní profil prohlížeče v `%LOCALAPPDATA%\GypsiVibeUploader\profil`,
takže nezasahuje do běžného Chromu a nekoliduje s ním.

## Jednou: přihlášení
Dvojklik na `gv-upload.exe` (nebo `gv-upload login`) otevře okno prohlížeče.
Přihlas se účtem kanálu Gypsi Vibe, počkej na YouTube Studio a okno zavři.

## Nahrání
```
gv-upload upload "C:\cesta\video.mp4" --title "Název"
```
Vypíše průběh a na konci `HOTOVO {"videoId": "...", "url": "..."}`.
Záznam všech nahrání: `%LOCALAPPDATA%\GypsiVibeUploader\nahrano.log`.

`gv-upload check` ověří, že je profil pořád přihlášený.

## Sestavení
```
cd uploader && GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o gv-upload.exe .
```
