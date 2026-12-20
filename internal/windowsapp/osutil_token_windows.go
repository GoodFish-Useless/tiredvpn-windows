//go:build windows

package windowsapp

import "golang.org/x/sys/windows"

func windowsCurrentProcessToken() windows.Token {
	return windows.GetCurrentProcessToken()
}

func tokenIsElevated(token windows.Token) bool {
	if token == 0 {
		return false
	}
	return token.IsElevated()
}
