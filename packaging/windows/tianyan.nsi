Unicode true
; Unified TianYan installer.
; The Components page selects Student (default) and/or Teacher.
; Build with:
; makensis -V2 -DSRCBIN=dist/windows-amd64/bin -DSRCDOCS=dist/windows-amd64/docs -DOUTFILE=dist/tianyan-setup.exe packaging/windows/tianyan.nsi

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "nsDialogs.nsh"

!define APPNAME "TianYan"
!define COMPANY "TianYan"
!define TASKNAME "TianYanStudent"

Name "${APPNAME}"
OutFile "${OUTFILE}"
RequestExecutionLevel admin
InstallDir "$PROGRAMFILES64\TianYan"
ShowInstDetails show
ShowUninstDetails show

!define MUI_ABORTWARNING
!define MUI_ICON "${NSISDIR}\Contrib\Graphics\Icons\win-install.ico"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
Page custom StudentPasswordPage StudentPasswordPageLeave
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_UNPAGE_CONFIRM
UninstPage custom un.StudentPasswordPage un.StudentPasswordPageLeave
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "SimpChinese"

Var InstallDialog
Var InstallPassword
Var InstallPasswordConfirm
Var InstallPasswordControl
Var InstallPasswordConfirmControl
Var UninstallDialog
Var UninstallPassword
Var UninstallPasswordControl

Function un.StudentPasswordPage
  IfFileExists "$INSTDIR\student.exe" 0 un.NoStudentPassword
  nsDialogs::Create 1018
  Pop $UninstallDialog
  ${If} $UninstallDialog == error
    Abort
  ${NSD_CreateLabel} 0 0 100% 24u "请输入学生端管理密码以完成卸载。"
  ${NSD_CreateLabel} 0 0 100% 24u "请输入学生端管理密码以完成卸载。"
  Pop $0
  ${NSD_CreatePassword} 0 32u 100% 14u ""
  Pop $UninstallPasswordControl
  nsDialogs::Show
  Return
un.NoStudentPassword:
  Abort
FunctionEnd

Function un.StudentPasswordPageLeave
  IfFileExists "$INSTDIR\student.exe" 0 un.NoStudentPasswordLeave
  ${NSD_GetText} $UninstallPasswordControl $UninstallPassword
  StrLen $0 $UninstallPassword
    MessageBox MB_ICONSTOP|MB_OK "请输入学生端管理密码。"
    MessageBox MB_ICONSTOP|MB_OK "请输入学生端管理密码。"
    Abort
  ${EndIf}
  Return
un.NoStudentPasswordLeave:
  Abort
FunctionEnd
Section "学生端（默认）" SecStudent
Section "学生端（默认）" SecStudent
  SectionIn 1
  SetOutPath "$INSTDIR"
  File "${SRCBIN}\student.exe"
  File "${SRCDOCS}\README.md"
  WriteRegStr HKLM "Software\${COMPANY}\Student" "InstallDir" "$INSTDIR"
  ${If} $InstallPassword != ""
    System::Call 'Kernel32::SetEnvironmentVariableW(w "TIANYAN_ADMIN_PASSWORD", w "$InstallPassword") i .r0'
  ${EndIf}
  ExecWait '"$INSTDIR\student.exe" -set-password' $0
  System::Call 'Kernel32::SetEnvironmentVariableW(w "TIANYAN_ADMIN_PASSWORD", w "") i .r1'
  MessageBox MB_ICONSTOP|MB_OK "学生端管理密码设置失败，安装已取消。"
  MessageBox MB_ICONSTOP|MB_OK "学生端管理密码设置失败，安装已取消。"
  Abort
studentPasswordOK:
  ExecWait '"$INSTDIR\student.exe" -install -daemon' $0
  MessageBox MB_ICONSTOP|MB_OK "学生端自动启动注册失败，安装已取消。"
  MessageBox MB_ICONSTOP|MB_OK "学生端自动启动注册失败，安装已取消。"
  Abort
studentTaskOK:
  CreateShortcut "$SMPROGRAMS\${COMPANY}\卸载学生端.lnk" "$INSTDIR\uninstall.exe"
  CreateShortcut "$SMPROGRAMS\${COMPANY}\学生端说明.lnk" "$INSTDIR\README.md"
  CreateShortcut "$SMPROGRAMS\${COMPANY}\学生端说明.lnk" "$INSTDIR\README.md"
SectionEnd
Section "教师端" SecTeacher
Section "教师端" SecTeacher
  SetOutPath "$INSTDIR"
  File "${SRCBIN}\teacher.exe"
  File "${SRCDOCS}\README.md"
  WriteRegStr HKLM "Software\${COMPANY}\Teacher" "InstallDir" "$INSTDIR"
  CreateShortcut "$DESKTOP\TianYan 教师端.lnk" "$INSTDIR\teacher.exe"
  CreateShortcut "$SMPROGRAMS\${COMPANY}\TianYan 教师端.lnk" "$INSTDIR\teacher.exe"
  CreateShortcut "$SMPROGRAMS\${COMPANY}\TianYan 教师端.lnk" "$INSTDIR\teacher.exe"
SectionEnd

Function .onInit
  ; Student is the safe/default choice. Teacher can be checked on the
  ; Components page; both can be selected for a combined classroom PC.
  SectionSetFlags ${SecTeacher} 0
FunctionEnd

Function StudentPasswordPage
  SectionGetFlags ${SecStudent} $0
  IntOp $0 $0 & ${SF_SELECTED}
  ${If} $0 == 0
    Abort
  ${EndIf}
  nsDialogs::Create 1018
  Pop $InstallDialog
  ${If} $InstallDialog == error
    Abort
  ${NSD_CreateLabel} 0 0 100% 24u "请为学生端设置管理密码（至少 4 个字符）。"
  ${NSD_CreateLabel} 0 0 100% 24u "请为学生端设置管理密码（至少 4 个字符）。"
  Pop $0
  ${NSD_CreatePassword} 0 32u 100% 14u ""
  ${NSD_CreateLabel} 0 58u 100% 20u "该密码用于打开学生端设置和卸载学生端。"
  ${NSD_CreateLabel} 0 58u 100% 20u "该密码用于打开学生端设置和卸载学生端。"
  Pop $0
  ${NSD_CreatePassword} 0 82u 100% 14u ""
  Pop $InstallPasswordConfirmControl
  nsDialogs::Show
FunctionEnd

Function StudentPasswordPageLeave
  SectionGetFlags ${SecStudent} $0
  IntOp $0 $0 & ${SF_SELECTED}
  ${If} $0 == 0
    Return
  ${EndIf}
  ${NSD_GetText} $InstallPasswordControl $InstallPassword
  ${NSD_GetText} $InstallPasswordConfirmControl $InstallPasswordConfirm
  StrLen $0 $InstallPassword
  ${If} $0 < 4
    MessageBox MB_ICONSTOP|MB_OK "学生端管理密码至少需要 4 个字符。"
    Abort
  ${EndIf}
  ${If} $InstallPassword != $InstallPasswordConfirm
    MessageBox MB_ICONSTOP|MB_OK "两次输入的密码不一致。"
    Abort
  ${EndIf}
FunctionEnd

Section -Core
  SetOutPath "$INSTDIR"
  WriteUninstaller "$INSTDIR\uninstall.exe"
SectionEnd

Section "Uninstall"
  IfFileExists "$INSTDIR\student.exe" 0 skipStudentAuth
  ${If} $UninstallPassword != ""
    System::Call 'Kernel32::SetEnvironmentVariableW(w "TIANYAN_ADMIN_PASSWORD", w "$UninstallPassword") i .r0'
  ${EndIf}
  ExecWait '"$INSTDIR\student.exe" -uninstall' $0
  System::Call 'Kernel32::SetEnvironmentVariableW(w "TIANYAN_ADMIN_PASSWORD", w "") i .r1'
  StrCmp $0 0 skipStudentAuth
  MessageBox MB_ICONSTOP|MB_OK "学生端密码验证失败，未执行卸载。"
  Abort
skipStudentAuth:
  ExecWait 'schtasks /End /TN "${TASKNAME}"'
  ExecWait 'schtasks /Delete /F /TN "${TASKNAME}"'
  ExecWait 'taskkill /F /IM student.exe'
  ExecWait 'taskkill /F /IM teacher.exe'
  Sleep 600
  Delete "$INSTDIR\student.exe"
  Delete "$INSTDIR\teacher.exe"
  Delete "$INSTDIR\README.md"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$DESKTOP\TianYan 教师端.lnk"
  RMDir /r "$SMPROGRAMS\${COMPANY}"
  DeleteRegKey HKLM "Software\${COMPANY}\Student"
  DeleteRegKey HKLM "Software\${COMPANY}\Teacher"
SectionEnd
