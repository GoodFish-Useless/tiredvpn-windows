//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func openFolder(path string) error {
	if path == "" {
		return fmt.Errorf("配置目录尚不可用")
	}
	return exec.Command("explorer.exe", path).Start()
}

func relaunchElevated() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// The single-instance lock must be released before the elevated copy
	// starts, otherwise the new process would see the old instance and exit.
	// A short-lived hidden PowerShell waits for this process to go away and
	// then asks Windows (UAC) to start the same executable elevated.
	escaped := strings.ReplaceAll(exe, "'", "''")
	script := fmt.Sprintf("Start-Sleep -Milliseconds 1200; Start-Process -FilePath '%s' -Verb RunAs", escaped)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法启动管理员重启助手：%w；请手动右键 TiredVPN.exe 并选择“以管理员身份运行”", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
