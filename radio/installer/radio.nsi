; Gypsi Vibe Radio – instalační program (NSIS 3, Unicode)
; Sestavení: radio/build.sh (makensis běží i na Linuxu)

Unicode true
!include "MUI2.nsh"

!ifndef VERSION
  !define VERSION "1.0.0"
!endif
!ifndef STAGE
  !define STAGE "..\build\stage"
!endif
!ifndef OUTFILE
  !define OUTFILE "..\build\GypsiVibeRadio-Setup.exe"
!endif

!define APPNAME "Gypsi Vibe Radio"
!define EXE "GypsiVibeRadio.exe"
!define UNINSTKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\GypsiVibeRadio"

Name "${APPNAME}"
OutFile "${OUTFILE}"
InstallDir "$LOCALAPPDATA\Programs\GypsiVibeRadio"
InstallDirRegKey HKCU "Software\GypsiVibeRadio" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma
BrandingText "Gypsi Vibe Radio ${VERSION}"

VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=1029 "ProductName" "${APPNAME}"
VIAddVersionKey /LANG=1029 "FileDescription" "Instalace ${APPNAME}"
VIAddVersionKey /LANG=1029 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1029 "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=1029 "CompanyName" "Gypsi Vibe"
VIAddVersionKey /LANG=1029 "LegalCopyright" "Gypsi Vibe"

!define MUI_ICON "${STAGE}\assets\ikona.ico"
!define MUI_UNICON "${STAGE}\assets\ikona.ico"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "Gypsi Vibe Radio ${VERSION}"
!define MUI_WELCOMEPAGE_TEXT "Tahle aplikace pustí tvoje písničky jako nonstop rádio na YouTube, s animovaným obrazem a názvem písně, která právě hraje.$\r$\n$\r$\nNepotřebuješ OBS. Stačí složka s hudbou a klíč streamu z YouTube Studia.$\r$\n$\r$\nKlikni na Další."
!define MUI_FINISHPAGE_RUN "$INSTDIR\${EXE}"
!define MUI_FINISHPAGE_RUN_TEXT "Spustit Gypsi Vibe Radio"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Czech"

Function .onInit
  ; zavřít běžící aplikaci (i její ffmpeg), ať jdou soubory přepsat
  nsExec::Exec 'taskkill /IM ${EXE} /F'
  nsExec::Exec `powershell -NoProfile -ExecutionPolicy Bypass -Command "Get-CimInstance Win32_Process -Filter \"Name='ffmpeg.exe'\" | Where-Object { $$_.CommandLine -like '*GypsiVibeRadio*' -or $$_.ExecutablePath -like '*GypsiVibeRadio*' } | ForEach-Object { Stop-Process -Id $$_.ProcessId -Force -ErrorAction SilentlyContinue }"`
  Sleep 1500
FunctionEnd

Section "Gypsi Vibe Radio (povinné)" SecMain
  SectionIn RO
  SetOutPath "$INSTDIR"
  File "${STAGE}\${EXE}"
  File "${STAGE}\README.txt"
  SetOutPath "$INSTDIR\ffmpeg"
  File /r "${STAGE}\ffmpeg\*.*"
  SetOutPath "$INSTDIR\assets"
  File /r "${STAGE}\assets\*.*"
  SetOutPath "$INSTDIR"

  CreateDirectory "$SMPROGRAMS\${APPNAME}"
  CreateShortcut "$SMPROGRAMS\${APPNAME}\${APPNAME}.lnk" "$INSTDIR\${EXE}" "" "$INSTDIR\assets\ikona.ico"
  CreateShortcut "$SMPROGRAMS\${APPNAME}\Odinstalovat.lnk" "$INSTDIR\Uninstall.exe"

  WriteUninstaller "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "Software\GypsiVibeRadio" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTKEY}" "DisplayName" "${APPNAME}"
  WriteRegStr HKCU "${UNINSTKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINSTKEY}" "Publisher" "Gypsi Vibe"
  WriteRegStr HKCU "${UNINSTKEY}" "DisplayIcon" "$INSTDIR\assets\ikona.ico"
  WriteRegStr HKCU "${UNINSTKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${UNINSTKEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTKEY}" "NoRepair" 1
SectionEnd

Section "Zástupce na ploše" SecDesktop
  CreateShortcut "$DESKTOP\${APPNAME}.lnk" "$INSTDIR\${EXE}" "" "$INSTDIR\assets\ikona.ico"
SectionEnd

Section "Spouštět s Windows (rádio se po zapnutí PC samo rozjede)" SecStartup
  CreateShortcut "$SMSTARTUP\${APPNAME}.lnk" "$INSTDIR\${EXE}" "--autostart" "$INSTDIR\assets\ikona.ico"
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecMain} "Aplikace, ffmpeg a obrázky na pozadí."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} "Ikona Gypsi Vibe Radio na ploše."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecStartup} "Aplikace se spustí potichu se startem Windows. Vysílat začne sama jen tehdy, když to v jejím nastavení zapneš."
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
  nsExec::Exec 'taskkill /IM ${EXE} /F'
  Sleep 1000
  Delete "$SMSTARTUP\${APPNAME}.lnk"
  Delete "$DESKTOP\${APPNAME}.lnk"
  RMDir /r "$SMPROGRAMS\${APPNAME}"
  RMDir /r "$INSTDIR\ffmpeg"
  RMDir /r "$INSTDIR\assets"
  Delete "$INSTDIR\${EXE}"
  Delete "$INSTDIR\README.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${UNINSTKEY}"
  DeleteRegKey HKCU "Software\GypsiVibeRadio"
  ; nastavení a klíč streamu v %APPDATA%\GypsiVibeRadio zůstávají
SectionEnd
