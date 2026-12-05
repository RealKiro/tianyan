; TianYan student installer. Installation sets a mandatory admin password;
; the uninstaller delegates authorization and cleanup to student.exe.
; Build: makensis -V2 -DSRCBIN=dist/windows-amd64/bin -DSRCDOCS=dist/windows-amd64/docs -DOUTFILE=dist/tianyan-student-setup.exe packaging/windows/student.nsi

!include "LogicLib.nsh"
!include "nsDialogs.nsh"

!define APPNAME "天眼学生端"
!define COMPANY "TianYan"
!define TASKNAME "TianYanStudent"

Name "${APPNAME}"
OutFile "${OUTFILE}"
RequestExecutionLevel admin
InstallDir "$PROGRAMFILES64\TianYan"
ShowInstDetails show
ShowUninstDetails show

Var InstallDialog
Var InstallCurrentPassword
Var InstallPassword
Var InstallPasswordConfirm
Var InstallCurrentPasswordControl
Var InstallPasswordControl
Var InstallPasswordConfirmControl
Var UninstallDialog
Var UninstallPassword
Var UninstallPasswordControl

Page custom StudentPasswordPage StudentPasswordPageLeave
Page instfiles
UninstPage uninstConfirm
UninstPage custom un.StudentPasswordPage un.StudentPasswordPageLeave
UninstPage instfiles

Function StudentPasswordPage
  nsDialogs::Create 1018
  Pop $InstallDialog
  ${If} $InstallDialog == error
    Abort
  ${EndIf}
  ${NSD_CreateLabel} 0 0 100% 18u "升级时填写当前管理密码；首次安装留空："
  Pop $0
  ${NSD_CreatePassword} 0 20u 100% 14u ""
  Pop $InstallCurrentPasswordControl
  ${NSD_CreateLabel} 0 46u 100% 18u "设置新的卸载管理密码（至少 4 个字符）："
  Pop $0
  ${NSD_CreatePassword} 0 66u 100% 14u ""
  Pop $InstallPasswordControl
  ${NSD_CreateLabel} 0 92u 100% 18u "请再次输入新密码确认："
  Pop $0
  ${NSD_CreatePassword} 0 112u 100% 14u ""
  Pop $InstallPasswordConfirmControl
  nsDialogs::Show
FunctionEnd

Function StudentPasswordPageLeave
  ${NSD_GetText} $InstallCurrentPasswordControl $InstallCurrentPassword
  ${NSD_GetText} $InstallPasswordControl $InstallPassword
  ${NSD_GetText} $InstallPasswordConfirmControl $InstallPasswordConfirm
  StrLen $0 $InstallPassword
  ${If} $0 < 4
    MessageBox MB_ICONSTOP|MB_OK "密码至少需要 4 个字符。"
    Abort
  ${EndIf}
  ${If} $InstallPassword != $InstallPasswordConfirm
    MessageBox MB_ICONSTOP|MB_OK "两次输入的密码不一致。"
    Abort
  ${EndIf}
  ${If} $InstallCurrentPassword != ""
    System::Call 'Kernel32::SetEnvironmentVariableW(w "TIANYAN_CURRENT_PASSWORD", w "$InstallCurrentPassword") i .r0'
  ${EndIf}
FunctionEnd

Function un.StudentPasswordPage
  nsDialogs::Create 1018
  Pop $UninstallDialog
  ${If} $UninstallDialog == error
    Abort
  ${EndIf}
  ${NSD_CreateLabel} 0 0 100% 24u "请输入安装时设置的管理密码以卸载学生端。"
  Pop $0
  ${NSD_CreatePassword} 0 32u 100% 14u ""
  Pop $UninstallPasswordControl
  nsDialogs::Show
FunctionEnd

Function un.StudentPasswordPageLeave
  ${NSD_GetText} $UninstallPasswordControl $UninstallPassword
  StrLen $0 $UninstallPassword
  ${If} $0 == 0
    MessageBox MB_ICONSTOP|MB_OK "必须输入管理密码才能卸载。"
    Abort
  ${EndIf}
FunctionEnd

Section "Install"
  SetOutPath "$INSTDIR"
  File "${SRCBIN}\student.exe"
  File "${SRCDOCS}\README.md"
  WriteRegStr HKLM "Software\${COMPANY}\Student" "InstallDir" "$INSTDIR"
  WriteUninstaller "$INSTDIR\uninstall.exe"

  ; Keep the password out of the process command line. A deployment tool can
  ; provide TIANYAN_ADMIN_PASSWORD for a silent installation.
  ${If} $InstallPassword != ""
    System::Call 'Kernel32::SetEnvironmentVariableW(w "TIANYAN_ADMIN_PASSWORD", w "$InstallPassword") i .r0'
  ${EndIf}
  ExecWait '"$INSTDIR\student.exe" -set-password' $0
  System::Call 'Kernel32::SetEnvironmentVariableW(w "TIANYAN_ADMIN_PASSWORD", w "") i .r1'
  System::Call 'Kernel32::SetEnvironmentVariableW(w "TIANYAN_CURRENT_PASSWORD", w "") i .r2'
  StrCmp $0 0 installPasswordOK
  MessageBox MB_ICONSTOP|MB_OK "设置管理密码失败，安装已取消。"
  Abort
installPasswordOK:

  ; Register a highest-available logon task and launch it immediately.
  ExecWait '"$INSTDIR\student.exe" -install -daemon' $0
  StrCmp $0 0 installTaskOK
  MessageBox MB_ICONSTOP|MB_OK "注册或启动开机自启任务失败，安装已取消。"
  Abort
installTaskOK:

  CreateDirectory "$SMPROGRAMS\${COMPANY}"
  CreateShortcut "$SMPROGRAMS\${COMPANY}\卸载学生端.lnk" "$INSTDIR\uninstall.exe"
  CreateShortcut "$SMPROGRAMS\${COMPANY}\学生端说明.md.lnk" "$INSTDIR\README.md"
  StrCpy $InstallPassword ""
  StrCpy $InstallPasswordConfirm ""
  StrCpy $InstallCurrentPassword ""
SectionEnd

Section "Uninstall"
  ; The verified client command writes the guardian stop marker, removes the
  ; startup task, restores hosts and removes its configuration. Without a
  ; valid password it exits non-zero and this uninstaller aborts.
  ${If} $UninstallPassword != ""
    System::Call 'Kernel32::SetEnvironmentVariableW(w "TIANYAN_ADMIN_PASSWORD", w "$UninstallPassword") i .r0'
  ${EndIf}
  ExecWait '"$INSTDIR\student.exe" -uninstall' $0
  System::Call 'Kernel32::SetEnvironmentVariableW(w "TIANYAN_ADMIN_PASSWORD", w "") i .r1'
  StrCmp $0 0 uninstallAuthorized
  MessageBox MB_ICONSTOP|MB_OK "管理密码验证失败，未执行卸载。"
  Abort
uninstallAuthorized:

  ExecWait 'schtasks /End /TN "${TASKNAME}"'
  ExecWait 'schtasks /Delete /F /TN "${TASKNAME}"'
  ExecWait 'taskkill /F /IM student.exe'
  Sleep 600
  Delete "$INSTDIR\student.exe"
  Delete "$INSTDIR\README.md"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  RMDir "$SMPROGRAMS\${COMPANY}"
  DeleteRegKey HKLM "Software\${COMPANY}\Student"
  StrCpy $UninstallPassword ""
SectionEnd
