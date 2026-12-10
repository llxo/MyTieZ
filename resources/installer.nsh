!include "LogicLib.nsh"
!include "nsDialogs.nsh"

LangString MYTIEZ_UNPAGE_TITLE ${LANG_SIMPCHINESE} "卸载选项"
LangString MYTIEZ_UNPAGE_TITLE ${LANG_TRADCHINESE} "解除安裝選項"
LangString MYTIEZ_UNPAGE_TITLE ${LANG_ENGLISH} "Uninstall Options"

LangString MYTIEZ_DELETE_DATA_CHECK ${LANG_SIMPCHINESE} "同时删除 MyTieZ 的本地数据"
LangString MYTIEZ_DELETE_DATA_CHECK ${LANG_TRADCHINESE} "同時刪除 MyTieZ 的本機資料"
LangString MYTIEZ_DELETE_DATA_CHECK ${LANG_ENGLISH} "Also remove local MyTieZ data"

LangString MYTIEZ_ELEVATED_TASK_HINT ${LANG_SIMPCHINESE} "检测到管理员开机自启计划任务，卸载时可能会弹出 UAC 权限确认以将其移除。"
LangString MYTIEZ_ELEVATED_TASK_HINT ${LANG_TRADCHINESE} "偵測到管理員開機自動啟動排程工作，解除安裝時可能會彈出 UAC 權限確認以將其移除。"
LangString MYTIEZ_ELEVATED_TASK_HINT ${LANG_ENGLISH} "An elevated autostart scheduled task was detected. A UAC prompt may appear during uninstall to remove it."

Var MyTieZRemoveData
Var MyTieZRemoveDataBox

Function un.HasElevatedAutostart
  Push $0
  Push $1
  StrCpy $1 "$SYSDIR\schtasks.exe"
  StrCpy $0 0
  ${If} ${FileExists} "$1"
    nsExec::Exec '"$1" /Query /TN "MyTieZ\ElevatedAutostart"'
    Pop $1
    ${If} $1 == 0
      StrCpy $0 1
    ${EndIf}
  ${EndIf}
  Pop $1
  Exch $0
FunctionEnd

!macro customUnPage
  IfFileExists "$LOCALAPPDATA\MyTieZ\*.*" +2 0
    Abort
  !insertmacro MUI_HEADER_TEXT "$(MYTIEZ_UNPAGE_TITLE)" ""
  nsDialogs::Create 1018
  Pop $0
  ${If} $0 == error
    Abort
  ${EndIf}
  ${NSD_CreateCheckbox} 0 8u 100% 14u "$(MYTIEZ_DELETE_DATA_CHECK)"
  Pop $MyTieZRemoveDataBox
  ${If} $MyTieZRemoveData == ${BST_CHECKED}
    ${NSD_Check} $MyTieZRemoveDataBox
  ${EndIf}
  Call un.HasElevatedAutostart
  Pop $0
  ${If} $0 == 1
    ${NSD_CreateLabel} 0 28u 100% 28u "$(MYTIEZ_ELEVATED_TASK_HINT)"
    Pop $0
  ${EndIf}
  nsDialogs::Show
!macroend

!macro customUnPageLeave
  ${NSD_GetState} $MyTieZRemoveDataBox $MyTieZRemoveData
!macroend

Function un.RemoveElevatedAutostart
  Push $0
  Push $1
  Call un.HasElevatedAutostart
  Pop $0
  ${If} $0 == 1
    StrCpy $1 "$SYSDIR\schtasks.exe"
    nsExec::Exec '"$1" /Delete /TN "MyTieZ\ElevatedAutostart" /F'
    Pop $0
    ${If} $0 != 0
      ${IfNot} ${Silent}
        ClearErrors
        ExecShellWait "runas" "$1" '/Delete /TN "MyTieZ\ElevatedAutostart" /F' SW_HIDE
        ClearErrors
      ${EndIf}
    ${EndIf}
  ${EndIf}
  Pop $1
  Pop $0
FunctionEnd

!macro customUnInstall
  Call un.RemoveElevatedAutostart
  ${If} $MyTieZRemoveData == ${BST_CHECKED}
    RMDir /r "$LOCALAPPDATA\MyTieZ"
  ${EndIf}
!macroend
