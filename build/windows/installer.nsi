; AI Remote Keeper installer (per-user, no administrator rights needed).
; Build: makensis /DVERSION=0.2.0 /DARCH=amd64 /DSRC=<dir with exes> /DOUT=<setup.exe> /DICON=<appicon.ico> installer.nsi
; Saved as UTF-8 with BOM: without it makensis reads the Japanese strings in the
; system code page and they turn into mojibake.
Unicode true
ManifestDPIAware true
RequestExecutionLevel user
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!include "FileFunc.nsh"

!define APPNAME "AI Remote Keeper"
!define APPEXE "AIRemoteKeeper.exe"
!define UNINSTKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\AIRemoteKeeper"
; Wails autostart registers this value name under HKCU\...\Run
!define RUNVALUE "ai-remote-keeper"

Name "${APPNAME}"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\${APPNAME}"
InstallDirRegKey HKCU "${UNINSTKEY}" "InstallLocation"
BrandingText "${APPNAME} ${VERSION}"

VIProductVersion "0.0.0.0"
VIAddVersionKey "ProductName" "${APPNAME}"
VIAddVersionKey "FileDescription" "${APPNAME} Setup"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "Apache License 2.0"

!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\${APPEXE}"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "Japanese"
!insertmacro MUI_LANGUAGE "English"

LangString SecApp ${LANG_JAPANESE} "AI Remote Keeper（必須）"
LangString SecApp ${LANG_ENGLISH} "AI Remote Keeper (required)"
LangString SecDesktop ${LANG_JAPANESE} "デスクトップにショートカットを作る"
LangString SecDesktop ${LANG_ENGLISH} "Desktop shortcut"
LangString Running ${LANG_JAPANESE} "AI Remote Keeper が動いています。終了してから続けます（待ち受けも止まります）。"
LangString Running ${LANG_ENGLISH} "AI Remote Keeper is running. It will be closed (hosts stop too)."

; The language follows the Windows display language (Japanese or English).

!macro StopApp
  nsExec::Exec 'taskkill /IM "${APPEXE}" /T'
  Sleep 1500
  nsExec::Exec 'taskkill /IM "${APPEXE}" /T /F'
  Sleep 500
!macroend

; Older names of this app (from the git history of this file):
;   AI Desk Keeper: AIDeskKeeper.exe + deskkeeper.exe, uninstall key AIDeskKeeper, Run value ai-desk-keeper
;   Machiuke AI:    MachiukeAI.exe + machiuke.exe,    uninstall key MachiukeAI,   Run value machiuke-ai
; A left-over old app starts at logon next to this one (different single-instance
; ID) and fights over the same folders, so remove it. Its settings and logs
; (%LOCALAPPDATA%\deskkeeper, %APPDATA%\deskkeeper, ...) stay: the app copies them.
Var OldDir

!macro RemoveLegacy NAME EXE CLI KEY RUNV
  nsExec::Exec 'taskkill /IM "${EXE}" /T'
  Sleep 1500
  nsExec::Exec 'taskkill /IM "${EXE}" /T /F'
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "${RUNV}"
  ReadRegStr $OldDir HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${KEY}" "InstallLocation"
  StrCmp $OldDir "" 0 +2
    StrCpy $OldDir "$LOCALAPPDATA\Programs\${NAME}"
  StrCmp $OldDir $INSTDIR legacy_links_${KEY}
  IfFileExists "$OldDir\Uninstall.exe" 0 legacy_manual_${KEY}
    ; _?= runs the old uninstaller in place and waits for it.
    ExecWait '"$OldDir\Uninstall.exe" /S _?=$OldDir'
    Delete "$OldDir\Uninstall.exe"
  legacy_manual_${KEY}:
  Delete "$OldDir\${EXE}"
  Delete "$OldDir\${CLI}"
  Delete "$OldDir\appicon.ico"
  RMDir "$OldDir"
  legacy_links_${KEY}:
  Delete "$SMPROGRAMS\${NAME}.lnk"
  Delete "$DESKTOP\${NAME}.lnk"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\${KEY}"
!macroend

Section "!$(SecApp)" SecMain
  SectionIn RO
  !insertmacro StopApp
  !insertmacro RemoveLegacy "AI Desk Keeper" "AIDeskKeeper.exe" "deskkeeper.exe" "AIDeskKeeper" "ai-desk-keeper"
  !insertmacro RemoveLegacy "Machiuke AI" "MachiukeAI.exe" "machiuke.exe" "MachiukeAI" "machiuke-ai"
  SetOutPath "$INSTDIR"
  File "${SRC}\${APPEXE}"
  File "${SRC}\remotekeeper.exe"
  File "/oname=appicon.ico" "${ICON}"
  WriteUninstaller "$INSTDIR\Uninstall.exe"

  CreateShortcut "$SMPROGRAMS\${APPNAME}.lnk" "$INSTDIR\${APPEXE}" "" "$INSTDIR\appicon.ico"

  WriteRegStr HKCU "${UNINSTKEY}" "DisplayName" "${APPNAME}"
  WriteRegStr HKCU "${UNINSTKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINSTKEY}" "Publisher" "AI Remote Keeper"
  WriteRegStr HKCU "${UNINSTKEY}" "DisplayIcon" "$INSTDIR\appicon.ico"
  WriteRegStr HKCU "${UNINSTKEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTKEY}" "URLInfoAbout" "https://github.com/lets2009/ai-remote-keeper"
  WriteRegStr HKCU "${UNINSTKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${UNINSTKEY}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINSTKEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTKEY}" "NoRepair" 1
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  IntFmt $0 "0x%08X" $0
  WriteRegDWORD HKCU "${UNINSTKEY}" "EstimatedSize" "$0"
SectionEnd

Section "$(SecDesktop)" SecDesktopShortcut
  CreateShortcut "$DESKTOP\${APPNAME}.lnk" "$INSTDIR\${APPEXE}" "" "$INSTDIR\appicon.ico"
SectionEnd

Section "Uninstall"
  !insertmacro StopApp
  ; Stop starting at login (the app's own setting), keep the user's settings and logs.
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "${RUNVALUE}"
  Delete "$SMPROGRAMS\${APPNAME}.lnk"
  Delete "$DESKTOP\${APPNAME}.lnk"
  Delete "$INSTDIR\${APPEXE}"
  Delete "$INSTDIR\remotekeeper.exe"
  Delete "$INSTDIR\appicon.ico"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${UNINSTKEY}"
SectionEnd
