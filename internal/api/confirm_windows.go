package api

import "golang.org/x/sys/windows"

// Only a user at the desktop can approve. No remote values except six digits.
func confirmManagement(code string) bool {
	title, _ := windows.UTF16PtrFromString("ComputeHub · 本机管理")
	msg, _ := windows.UTF16PtrFromString("允许这个浏览器管理当前 ComputeHub 实例吗？\n\n可重启或关闭本机服务，真实模式还可管理 SSH 连接。\n\n请核对网页上的编号 " + code + "。\n仅在你刚发起操作且编号一致时选择“是”。\n\n授权在浏览器会话结束或服务重启时失效。")
	answer, err := windows.MessageBox(0, msg, title, windows.MB_YESNO|windows.MB_DEFBUTTON2|windows.MB_ICONQUESTION|windows.MB_SETFOREGROUND)
	return err == nil && answer == 6 // IDYES
}
