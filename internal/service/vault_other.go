//go:build !windows

package service

func systemVault() vault { return nil }
