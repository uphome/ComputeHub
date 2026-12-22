package main

import "golang.org/x/sys/windows"

func showLaunchError(message string) {
	title, _ := windows.UTF16PtrFromString("ComputeHub")
	text, err := windows.UTF16PtrFromString(message)
	if err == nil {
		windows.MessageBox(0, text, title, windows.MB_OK|windows.MB_ICONERROR|windows.MB_SETFOREGROUND)
	}
}

func openBrowser(url string) error {
	target, err := windows.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, target, nil, nil, windows.SW_SHOWNORMAL)
}
