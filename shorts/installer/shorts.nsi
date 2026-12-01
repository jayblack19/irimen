; Gypsi Vibe Shorts – instalační program (NSIS 3, Unicode)
; Sestavení: shorts/build.sh (makensis běží i na Linuxu)

Unicode true
!include "MUI2.nsh"

!ifndef VERSION
  !define VERSION "1.0.0"
!endif
!ifndef STAGE
  !define STAGE "..\build\stage"
!endif
!ifndef OUTFILE
  !define OUTFILE "..\build\GypsiVibeShorts-Setup.exe"
!endif

!define APPNAME "Gypsi Vibe Shorts"
!define EXE "GypsiVibeShorts.exe"
!define UNINSTKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\GypsiVibeShorts"

Name "${APPNAME}"
OutFile "${OUTFILE}"
InstallDir "$LOCALAPPDATA\Programs\GypsiVibeShorts"
InstallDirRegKey HKCU "Software\GypsiVibeShorts" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma
BrandingText "Gypsi Vibe Shorts ${VERSION}"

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
!define MUI_WELCOMEPAGE_TITLE "Gypsi Vibe Shorts ${VERSION}"
!define MUI_WELCOMEPAGE_TEXT "Z dílu seriálu nebo z klipu udělá jedním kliknutím 3–4 Shorts: sama najde nejlepší místa, ořízne obraz na výšku, přidá háček nahoře, animované titulky a titulky cs/sk/en/hu pro YouTube.$\r$\n$\r$\nNic nenahrává na internet, Shorts uloží do složky Shorts vedle videa.$\r$\n$\r$\nKlikni na Další."
!define MUI_FINISHPAGE_RUN "$INSTDIR\${EXE}"
!define MUI_FINISHPAGE_RUN_TEXT "Spustit Gypsi Vibe Shorts"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Czech"

Function .onInit
  nsExec::Exec 'taskkill /IM ${EXE} /F'
  Sleep 800
FunctionEnd

Section "Gypsi Vibe Shorts (povinné)" SecMain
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

  ; pravé tlačítko na videu: "Vyrobit Shorts (Gypsi Vibe)"
  WriteRegStr HKCU "Software\Classes\SystemFileAssociations\video\shell\GypsiVibeShorts" "" "Vyrobit Shorts (Gypsi Vibe)"
  WriteRegStr HKCU "Software\Classes\SystemFileAssociations\video\shell\GypsiVibeShorts" "Icon" "$INSTDIR\assets\ikona.ico"
  WriteRegStr HKCU "Software\Classes\SystemFileAssociations\video\shell\GypsiVibeShorts\command" "" '"$INSTDIR\${EXE}" --video "%1"'

  WriteUninstaller "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "Software\GypsiVibeShorts" "InstallDir" "$INSTDIR"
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

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecMain} "Aplikace, ffmpeg a písma. Přidá i položku „Vyrobit Shorts (Gypsi Vibe)“ do nabídky pravého tlačítka na videu."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} "Ikona Gypsi Vibe Shorts na ploše."
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
  nsExec::Exec 'taskkill /IM ${EXE} /F'
  Sleep 800
  Delete "$DESKTOP\${APPNAME}.lnk"
  RMDir /r "$SMPROGRAMS\${APPNAME}"
  RMDir /r "$INSTDIR\ffmpeg"
  RMDir /r "$INSTDIR\assets"
  Delete "$INSTDIR\${EXE}"
  Delete "$INSTDIR\README.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "Software\Classes\SystemFileAssociations\video\shell\GypsiVibeShorts"
  DeleteRegKey HKCU "${UNINSTKEY}"
  DeleteRegKey HKCU "Software\GypsiVibeShorts"
  ; nastavení v %APPDATA%\GypsiVibeShorts a hotové Shorts zůstávají
SectionEnd
