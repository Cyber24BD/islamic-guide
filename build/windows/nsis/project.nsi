Unicode true

####
## Islamic Guide — per-user NSIS installer (no admin prompt, installs under %LOCALAPPDATA%\Programs).
## Built by `wails3 task windows:package` (or `task windows:package`):
##   makensis -DARG_WAILS_AMD64_BINARY=<repo>\bin\islamic-guide.exe project.nsi
####
!define INFO_PROJECTNAME    "islamic-guide"
!define INFO_COMPANYNAME    "Islamic Guide"
!define INFO_PRODUCTNAME    "Islamic Guide"
!define INFO_PRODUCTVERSION "0.1.0"
!define INFO_COPYRIGHT      "(c) 2026, Abid Shahriar Sakib"
!define PRODUCT_EXECUTABLE  "islamic-guide.exe"
!define UNINST_KEY_NAME     "IslamicGuide"
!define WAILS_INSTALL_SCOPE "user"

!include "wails_tools.nsh"

VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion    "${INFO_PRODUCTVERSION}.0"

VIAddVersionKey "CompanyName"     "${INFO_COMPANYNAME}"
VIAddVersionKey "FileDescription" "${INFO_PRODUCTNAME} Installer"
VIAddVersionKey "ProductVersion"  "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion"     "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright"  "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName"     "${INFO_PRODUCTNAME}"

ManifestDPIAware true

!include "MUI.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_ABORTWARNING

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"

Name "${INFO_PRODUCTNAME}"
OutFile "..\..\..\bin\${INFO_PROJECTNAME}-${ARCH}-installer.exe"
InstallDir "$LOCALAPPDATA\Programs\Islamic Guide"
InstallDirRegKey HKCU "${UNINST_KEY}" "InstallLocation"
ShowInstDetails show

Function .onInit
    !insertmacro wails.checkArchitecture
    ; Refuse to overwrite a running copy.
    FindWindow $0 "" "${INFO_PRODUCTNAME}"
    StrCmp $0 0 continue
    MessageBox MB_OKCANCEL|MB_ICONEXCLAMATION "${INFO_PRODUCTNAME} appears to be running. Close it and choose OK to continue." IDOK continue
    Abort
    continue:
FunctionEnd

Section "Install"
    !insertmacro wails.setShellContext
    !insertmacro wails.webview2runtime

    SetOutPath $INSTDIR
    !insertmacro wails.files

    CreateShortcut "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}" "" "$INSTDIR\${PRODUCT_EXECUTABLE}" 0

    !insertmacro wails.writeUninstaller
SectionEnd

Section "uninstall"
    !insertmacro wails.setShellContext

    ; Remove the WebView2 user-data folder created by the app, then the program files.
    RMDir /r "$LOCALAPPDATA\${INFO_COMPANYNAME}"
    Delete "$INSTDIR\${PRODUCT_EXECUTABLE}"
    RMDir /r "$INSTDIR"

    Delete "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk"

    !insertmacro wails.deleteUninstaller
SectionEnd
