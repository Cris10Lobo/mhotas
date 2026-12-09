; mHOTAS Windows installer. Built by the release workflow:
;   makensis -DVERSION=0.1.0-alpha.1 -DNUMVERSION=0.1.0.0 -DEXE=<mhotas.exe> \
;            -DCONFIG=<config.json> [-DDLL=<SimConnect.dll>] -DOUTFILE=<setup.exe> installer.nsi
; Paths are relative to this file's folder.

Unicode true
ManifestDPIAware true
!include "MUI2.nsh"

Name "mHOTAS"
OutFile "${OUTFILE}"
InstallDir "$PROGRAMFILES64\mHOTAS"
RequestExecutionLevel admin

VIProductVersion "${NUMVERSION}"
VIFileVersion "${NUMVERSION}"
VIAddVersionKey "ProductName" "mHOTAS"
VIAddVersionKey "FileDescription" "mHOTAS Setup"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "MIT License"

!define UNINST_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\mHOTAS"
!define MUI_ICON "icon.ico"
!define MUI_UNICON "icon.ico"
!define MUI_ABORTWARNING
!define MUI_COMPONENTSPAGE_NODESC
!define MUI_PAGE_HEADER_TEXT "Choose when mHOTAS starts"
!define MUI_PAGE_HEADER_SUBTEXT "You can change these later in the app's Settings."
!define MUI_COMPONENTSPAGE_TEXT_TOP "mHOTAS waits quietly in the tray until the sim and your phone connect."
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Open mHOTAS"
!define MUI_FINISHPAGE_RUN_FUNCTION OpenApp

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

; The installer is elevated; going through Explorer starts the app as the
; signed-in user instead of as admin.
Function OpenApp
  Exec '"$WINDIR\explorer.exe" "$INSTDIR\mhotas.exe"'
FunctionEnd

Section "mHOTAS" SecMain
  SectionIn RO
  SetRegView 64
  nsExec::Exec 'taskkill /F /IM mhotas.exe' ; a running copy holds the exe open
  SetOutPath $INSTDIR
  File "/oname=mhotas.exe" "${EXE}"
  File "/oname=config.json" "${CONFIG}"
  !ifdef DLL
    File "/oname=SimConnect.dll" "${DLL}"
  !endif
  WriteUninstaller "$INSTDIR\uninstall.exe"
  CreateShortcut "$SMPROGRAMS\mHOTAS.lnk" "$INSTDIR\mhotas.exe"

  ; Without this the phone can't reach the PC until the user answers
  ; Windows' first-run firewall prompt for the right network type.
  nsExec::Exec 'netsh advfirewall firewall delete rule name="mHOTAS"'
  nsExec::Exec 'netsh advfirewall firewall add rule name="mHOTAS" dir=in action=allow protocol=UDP program="$INSTDIR\mhotas.exe" enable=yes'

  ; Reinstalling with a box unticked must undo an earlier install's choice.
  ExecWait '"$INSTDIR\mhotas.exe" --autostart=off'

  WriteRegStr HKLM "${UNINST_KEY}" "DisplayName" "mHOTAS"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${UNINST_KEY}" "Publisher" "mHOTAS"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\mhotas.exe"
  WriteRegStr HKLM "${UNINST_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKLM "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoRepair" 1
SectionEnd

Section "Start with Windows (in the tray)" SecWindows
  ExecWait '"$INSTDIR\mhotas.exe" --autostart=windows'
SectionEnd

Section "Start with MSFS 2024" SecMSFS
  ExecWait '"$INSTDIR\mhotas.exe" --autostart=msfs'
SectionEnd

Section "Uninstall"
  SetRegView 64
  nsExec::Exec 'taskkill /F /IM mhotas.exe'
  ExecWait '"$INSTDIR\mhotas.exe" --autostart=off'
  nsExec::Exec 'netsh advfirewall firewall delete rule name="mHOTAS"'

  Delete "$INSTDIR\mhotas.exe"
  Delete "$INSTDIR\config.json"
  Delete "$INSTDIR\SimConnect.dll"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\mHOTAS.lnk"
  RMDir /r "$APPDATA\mhotas.exe" ; WebView2's cache, named after the exe
  DeleteRegKey HKLM "${UNINST_KEY}"

  MessageBox MB_YESNO|MB_DEFBUTTON2 "Also delete your mHOTAS settings and calibration?" /SD IDNO IDNO keep
    RMDir /r "$APPDATA\mhotas"
  keep:
SectionEnd
