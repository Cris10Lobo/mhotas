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
!define MUI_PAGE_HEADER_TEXT "Startup options"
!define MUI_PAGE_HEADER_SUBTEXT "These can be changed later in Settings."
!define MUI_COMPONENTSPAGE_TEXT_TOP "Choose when mHOTAS starts automatically. It runs in the system tray."
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Open mHOTAS"
!define MUI_FINISHPAGE_RUN_FUNCTION OpenApp

; No directory page: the uninstaller runs mhotas.exe elevated, so it must
; live where only admins can write (Program Files).
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Function .onInit
  SetRegView 64
FunctionEnd

Function un.onInit
  SetRegView 64
FunctionEnd

; The installer is elevated; going through Explorer starts the app as the
; signed-in user instead of as admin.
Function OpenApp
  Exec '"$WINDIR\explorer.exe" "$INSTDIR\mhotas.exe"'
FunctionEnd

Section "mHOTAS" SecMain
  SectionIn RO
  nsExec::Exec 'taskkill /F /IM mhotas.exe' ; a running copy holds the exe open
  SetOutPath $INSTDIR
  File "/oname=mhotas.exe" "${EXE}"
  File "/oname=config.json" "${CONFIG}"
  !ifdef DLL
    File "/oname=SimConnect.dll" "${DLL}"
  !endif
  WriteUninstaller "$INSTDIR\uninstall.exe"
  ; All users' Start menu: the elevated account may not be the signed-in one.
  SetShellVarContext all
  CreateShortcut "$SMPROGRAMS\mHOTAS.lnk" "$INSTDIR\mhotas.exe"
  SetShellVarContext current

  ; Without this the phone can't reach the PC until the user answers
  ; Windows' first-run firewall prompt. The server takes unauthenticated
  ; commands, so only from the local subnet on non-public networks.
  nsExec::Exec 'netsh advfirewall firewall delete rule name="mHOTAS"'
  nsExec::Exec 'netsh advfirewall firewall add rule name="mHOTAS" dir=in action=allow protocol=UDP profile=private,domain remoteip=localsubnet program="$INSTDIR\mhotas.exe" enable=yes'

  ; Startup entries are per user, and an elevated installer may be running
  ; as a different admin account, so only record the choice here: the app
  ; applies it for each user at their next launch (the Finish page's
  ; "Open mHOTAS" launches it as the signed-in user).
  WriteRegStr HKLM "Software\mHOTAS" "Startup" ""
  ; Lets the app tell a reinstall from the install it already applied.
  System::Call 'kernel32::GetSystemTimeAsFileTime(*l .r0)'
  WriteRegStr HKLM "Software\mHOTAS" "InstallId" "$0"

  WriteRegStr HKLM "${UNINST_KEY}" "DisplayName" "mHOTAS"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${UNINST_KEY}" "Publisher" "mHOTAS"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\mhotas.exe"
  WriteRegStr HKLM "${UNINST_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKLM "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoRepair" 1
SectionEnd

Section "Start with Windows" SecWindows
  ReadRegStr $0 HKLM "Software\mHOTAS" "Startup"
  WriteRegStr HKLM "Software\mHOTAS" "Startup" "$0windows,"
SectionEnd

Section "Start with MSFS 2024" SecMSFS
  ReadRegStr $0 HKLM "Software\mHOTAS" "Startup"
  WriteRegStr HKLM "Software\mHOTAS" "Startup" "$0msfs,"
SectionEnd

Section "Uninstall"
  nsExec::Exec 'taskkill /F /IM mhotas.exe'
  ; ponytail: clears the startup entries of the account running the
  ; uninstaller; with over-the-shoulder elevation the signed-in user's stale
  ; entries stay (Windows skips a Run entry whose exe is gone). Fix needs a
  ; run-as-user step, e.g. the UAC plugin.
  ExecWait '"$INSTDIR\mhotas.exe" --autostart=off'
  nsExec::Exec 'netsh advfirewall firewall delete rule name="mHOTAS"'

  Delete "$INSTDIR\mhotas.exe"
  Delete "$INSTDIR\config.json"
  Delete "$INSTDIR\SimConnect.dll"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  SetShellVarContext all
  Delete "$SMPROGRAMS\mHOTAS.lnk"
  SetShellVarContext current
  RMDir /r "$APPDATA\mhotas.exe" ; WebView2's cache, named after the exe
  DeleteRegKey HKLM "${UNINST_KEY}"
  DeleteRegKey HKLM "Software\mHOTAS"
  ; Settings (%APPDATA%\mhotas) are kept: the elevated uninstaller's
  ; $APPDATA may belong to another admin account, not the user's.
SectionEnd
