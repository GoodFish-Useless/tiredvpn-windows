//go:build windows

package windowsapp

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

const startAtLoginValueName = "TiredVPN"
const startAtLoginKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func isElevated() bool {
	token := windowsCurrentProcessToken()
	if token == 0 {
		return false
	}
	return tokenIsElevated(token)
}

func tunDLLAvailable() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(exe), "wintun.dll")); err == nil {
		return true
	}
	return false
}

func setAutoStart(enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, startAtLoginKey, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("打开开机启动注册表项: %w", err)
	}
	defer key.Close()
	if !enabled {
		if err := key.DeleteValue(startAtLoginValueName); err != nil && !errors.Is(err, os.ErrNotExist) {
			// DeleteValue returns ERROR_FILE_NOT_FOUND when the value is
			// already absent; that is success for disabling.
			if !isNotFound(err) {
				return fmt.Errorf("移除开机启动项: %w", err)
			}
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	command := fmt.Sprintf("\"%s\" --minimized", exe)
	if err := key.SetStringValue(startAtLoginValueName, command); err != nil {
		return fmt.Errorf("写入开机启动项: %w", err)
	}
	return nil
}

func autoStartCommand() string {
	key, err := registry.OpenKey(registry.CURRENT_USER, startAtLoginKey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	value, _, err := key.GetStringValue(startAtLoginValueName)
	if err != nil {
		return ""
	}
	return value
}
