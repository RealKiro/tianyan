; 天眼教师端 Windows 安装程序（NSIS）
; 构建（CI 内）：makensis -V2 -DSRCBIN=dist/windows-amd64/bin -DOUTFILE=dist/tianyan-teacher-setup.exe packaging/windows/teacher.nsi

!define APPNAME "天眼教师端"
!define COMPANY "TianYan"

Name "${APPNAME}"
OutFile "${OUTFILE}"
; 安装程序/卸载程序使用同一图标（路径由 CI 传入 SRCDOCS=dist/.../docs）
!define MUI_ICON "${SRCDOCS}\..\tianyan.ico"
!define MUI_UNICON "${SRCDOCS}\..\tianyan.ico"
; 经典界面图标（无 MUI2 时也生效）
Icon "${SRCDOCS}\..\tianyan.ico"
UninstallIcon "${SRCDOCS}\..\tianyan.ico"
RequestExecutionLevel admin
InstallDir "$PROGRAMFILES64\TianYan"
InstallDirRegKey HKLM "Software\${COMPANY}\Teacher" "InstallDir"
ShowInstDetails show
ShowUninstDetails show

Page directory
Page instfiles
UninstPage uninstConfirm
UninstPage instfiles

Section "Install"
  SetOutPath "$INSTDIR"
  File "${SRCBIN}\teacher.exe"
  File "${SRCDOCS}\README.md"
  File "${SRCDOCS}\..\tianyan.ico"

  ; Qt 原生外壳 + 运行库：CI 里由 windeployqt 生成，本地没构建时自动跳过。
  File /nonfatal "${SRCBIN}\tianyan-shell.exe"
  File /nonfatal "${SRCBIN}\*.dll"
  File /nonfatal /r "${SRCBIN}\platforms"
  File /nonfatal /r "${SRCBIN}\styles"
  File /nonfatal /r "${SRCBIN}\imageformats"
  File /nonfatal /r "${SRCBIN}\iconengines"
  File /nonfatal /r "${SRCBIN}\tls"
  File /nonfatal /r "${SRCBIN}\generic"

  WriteRegStr HKLM "Software\${COMPANY}\Teacher" "InstallDir" "$INSTDIR"
  WriteUninstaller "$INSTDIR\uninstall.exe"
  CreateDirectory "$SMPROGRAMS\${COMPANY}"
  CreateShortcut "$DESKTOP\天眼教师端.lnk" "$INSTDIR\teacher.exe" "" "$INSTDIR\tianyan.ico"
  CreateShortcut "$SMPROGRAMS\${COMPANY}\天眼教师端.lnk" "$INSTDIR\teacher.exe" "" "$INSTDIR\tianyan.ico"
  CreateShortcut "$SMPROGRAMS\${COMPANY}\卸载教师端.lnk" "$INSTDIR\uninstall.exe"
SectionEnd

Section "Uninstall"
  ExecWait 'taskkill /F /IM teacher.exe'
  Sleep 400
  Delete "$INSTDIR\teacher.exe"
  Delete "$INSTDIR\README.md"
  Delete "$INSTDIR\tianyan.ico"
  Delete "$INSTDIR\uninstall.exe"
  Delete "$DESKTOP\天眼教师端.lnk"
  RMDir /r "$SMPROGRAMS\${COMPANY}"
  RMDir /r "$INSTDIR"
  DeleteRegKey HKLM "Software\${COMPANY}\Teacher"
SectionEnd
