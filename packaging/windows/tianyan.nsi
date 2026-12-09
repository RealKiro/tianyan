Unicode true
!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "nsDialogs.nsh"
!define COMPANY "TianYan"
!define TASKNAME "TianYanStudent"
!define MUI_ICON "${SRCDOCS}\..\tianyan.ico"
!define MUI_UNICON "${SRCDOCS}\..\tianyan.ico"
Name "TianYan"
OutFile "${OUTFILE}"
RequestExecutionLevel admin
InstallDir "$PROGRAMFILES64\TianYan"
ShowInstDetails show
ShowUninstDetails show
!define MUI_ABORTWARNING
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

Section "Student Client (Default)" SecStudent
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
  StrCmp $0 0 studentPasswordOK
  MessageBox MB_ICONSTOP|MB_OK "Student password operation failed."
  Abort
studentPasswordOK:
  ExecWait '"$INSTDIR\student.exe" -install -daemon' $0
  StrCmp $0 0 studentTaskOK
  MessageBox MB_ICONSTOP|MB_OK "Please enter the student management password."
  Abort
studentTaskOK:
  CreateDirectory "$SMPROGRAMS\${COMPANY}"
  CreateShortcut "$SMPROGRAMS\${COMPANY}\Uninstall Student.lnk" "$INSTDIR\uninstall.exe"
  CreateShortcut "$SMPROGRAMS\${COMPANY}\Student README.lnk" "$INSTDIR\README.md"
SectionEnd

Section "Teacher Client" SecTeacher
  SetOutPath "$INSTDIR"
  File "${SRCBIN}\teacher.exe"
  File "${SRCDOCS}\README.md"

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
  CreateDirectory "$SMPROGRAMS\${COMPANY}"
  CreateShortcut "$DESKTOP\TianYan Teacher.lnk" "$INSTDIR\teacher.exe"
  CreateShortcut "$SMPROGRAMS\${COMPANY}\TianYan Teacher.lnk" "$INSTDIR\teacher.exe"
SectionEnd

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
  MessageBox MB_ICONSTOP|MB_OK "Student password verification failed."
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
  Delete "$DESKTOP\TianYan Teacher.lnk"
  RMDir /r "$INSTDIR"
  RMDir /r "$SMPROGRAMS\${COMPANY}"
  DeleteRegKey HKLM "Software\${COMPANY}\Student"
  DeleteRegKey HKLM "Software\${COMPANY}\Teacher"
SectionEnd

Function .onInit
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
  ${EndIf}
  ${NSD_CreateLabel} 0 0 100% 24u "Set a student management password (4+ characters)."
  Pop $0
  ${NSD_CreatePassword} 0 32u 100% 14u ""
  Pop $InstallPasswordControl
  ${NSD_CreateLabel} 0 58u 100% 20u "This password opens student settings and uninstall."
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
  MessageBox MB_ICONSTOP|MB_OK "Please enter the student management password."
    Abort
  ${EndIf}
  ${If} $InstallPassword != $InstallPasswordConfirm
  MessageBox MB_ICONSTOP|MB_OK "Please enter the student management password."
    Abort
  ${EndIf}
FunctionEnd

Function un.StudentPasswordPage
  IfFileExists "$INSTDIR\student.exe" 0 un.NoStudentPassword
  nsDialogs::Create 1018
  Pop $UninstallDialog
  ${If} $UninstallDialog == error
    Abort
  ${EndIf}
  ${NSD_CreateLabel} 0 58u 100% 20u "This password opens student settings and uninstall."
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
  ${If} $0 == 0
  MessageBox MB_ICONSTOP|MB_OK "Please enter the student management password."
    Abort
  ${EndIf}
  Return
un.NoStudentPasswordLeave:
  Abort
FunctionEnd
