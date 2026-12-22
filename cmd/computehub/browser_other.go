//go:build !windows

package main

import (
	"os"
	"os/exec"
	"runtime"
)

// Terminal builds already print launch errors to stderr.
func showLaunchError(string) {}

func openBrowser(url string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", url).Run()
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return nil
	}
	return exec.Command("xdg-open", url).Run()
}
