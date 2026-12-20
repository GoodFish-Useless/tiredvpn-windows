//go:build windows

package windowsapp

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const internetSettingsKey = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// Keep local and common private destinations out of the proxy, matching the
// default bypass behaviour users expect from a desktop proxy client.
const defaultProxyOverride = "localhost;127.*;10.*;172.16.*;172.17.*;172.18.*;172.19.*;172.20.*;172.21.*;172.22.*;172.23.*;172.24.*;172.25.*;172.26.*;172.27.*;172.28.*;172.29.*;172.30.*;172.31.*;192.168.*;<local>"

// ProxyBackup is a crash-safe snapshot of the WinINET proxy configuration.
// Presence flags matter: "value absent" and "value exists but is empty" are
// different when it is time to restore the user's original settings.
type ProxyBackup struct {
	Enable        uint32 `json:"enable,omitempty"`
	EnableSet     bool   `json:"enableSet,omitempty"`
	Server        string `json:"server,omitempty"`
	ServerSet     bool   `json:"serverSet,omitempty"`
	Override      string `json:"override,omitempty"`
	OverrideSet   bool   `json:"overrideSet,omitempty"`
	AutoConfigURL string `json:"autoConfigUrl,omitempty"`
	AutoConfigSet bool   `json:"autoConfigUrlSet,omitempty"`
	AutoDetect    uint32 `json:"autoDetect,omitempty"`
	AutoDetectSet bool   `json:"autoDetectSet,omitempty"`
}

func openInternetSettingsKey() (registry.Key, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettingsKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err == nil {
		return key, nil
	}
	key, _, err = registry.CreateKey(registry.CURRENT_USER, internetSettingsKey, registry.QUERY_VALUE|registry.SET_VALUE)
	return key, err
}

func readInternetSettingsKey() (registry.Key, error) {
	return registry.OpenKey(registry.CURRENT_USER, internetSettingsKey, registry.QUERY_VALUE)
}

func captureSystemProxyBackup() (*ProxyBackup, error) {
	key, err := readInternetSettingsKey()
	if err != nil {
		return nil, fmt.Errorf("打开 Internet Settings: %w", err)
	}
	defer key.Close()
	b := &ProxyBackup{}
	if v, _, err := key.GetIntegerValue("ProxyEnable"); err == nil {
		b.Enable, b.EnableSet = uint32(v), true
	}
	if v, _, err := key.GetStringValue("ProxyServer"); err == nil {
		b.Server, b.ServerSet = v, true
	}
	if v, _, err := key.GetStringValue("ProxyOverride"); err == nil {
		b.Override, b.OverrideSet = v, true
	}
	if v, _, err := key.GetStringValue("AutoConfigURL"); err == nil {
		b.AutoConfigURL, b.AutoConfigSet = v, true
	}
	if v, _, err := key.GetIntegerValue("AutoDetect"); err == nil {
		b.AutoDetect, b.AutoDetectSet = uint32(v), true
	}
	return b, nil
}

func applySystemProxy(port int) error {
	key, err := openInternetSettingsKey()
	if err != nil {
		return fmt.Errorf("打开 Internet Settings: %w", err)
	}
	defer key.Close()
	if err := key.SetDWordValue("ProxyEnable", 1); err != nil {
		return fmt.Errorf("设置 ProxyEnable: %w", err)
	}
	if err := key.SetStringValue("ProxyServer", fmt.Sprintf("127.0.0.1:%d", port)); err != nil {
		return fmt.Errorf("设置 ProxyServer: %w", err)
	}
	if err := key.SetStringValue("ProxyOverride", defaultProxyOverride); err != nil {
		return fmt.Errorf("设置 ProxyOverride: %w", err)
	}
	// A PAC URL outranks the static ProxyServer in most WinINET clients.
	_ = key.DeleteValue("AutoConfigURL")
	_ = key.SetDWordValue("AutoDetect", 0)
	notifyProxyChanged()
	return nil
}

func restoreSystemProxyBackup(b *ProxyBackup) error {
	if b == nil {
		return nil
	}
	key, err := openInternetSettingsKey()
	if err != nil {
		return fmt.Errorf("打开 Internet Settings: %w", err)
	}
	defer key.Close()
	restoreDWORD(key, "ProxyEnable", b.Enable, b.EnableSet)
	restoreString(key, "ProxyServer", b.Server, b.ServerSet)
	restoreString(key, "ProxyOverride", b.Override, b.OverrideSet)
	restoreString(key, "AutoConfigURL", b.AutoConfigURL, b.AutoConfigSet)
	restoreDWORD(key, "AutoDetect", b.AutoDetect, b.AutoDetectSet)
	notifyProxyChanged()
	return nil
}

func restoreDWORD(key registry.Key, name string, value uint32, set bool) {
	if set {
		_ = key.SetDWordValue(name, value)
	} else {
		_ = key.DeleteValue(name)
	}
}

func restoreString(key registry.Key, name, value string, set bool) {
	if set {
		_ = key.SetStringValue(name, value)
	} else {
		_ = key.DeleteValue(name)
	}
}

// systemProxyIsOurs is deliberately strict. On shutdown we only restore the
// saved values if the visible settings still point at the port this app set;
// if another program (or the user) changed them in the meantime, those
// settings are theirs and must not be overwritten.
func systemProxyIsOurs(port int) bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettingsKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	enabled64, _, err := key.GetIntegerValue("ProxyEnable")
	enabled := uint32(enabled64)
	if err != nil || enabled == 0 {
		return false
	}
	server, _, err := key.GetStringValue("ProxyServer")
	if err != nil {
		return false
	}
	want := fmt.Sprintf("127.0.0.1:%d", port)
	server = strings.TrimSpace(server)
	if server == want {
		return true
	}
	for _, part := range strings.Split(server, ";") {
		if strings.TrimSpace(part) == "http="+want {
			return true
		}
	}
	return false
}

func notifyProxyChanged() {
	wininet := windows.NewLazySystemDLL("wininet.dll")
	setOption := wininet.NewProc("InternetSetOptionW")
	// INTERNET_OPTION_SETTINGS_CHANGED = 39, INTERNET_OPTION_REFRESH = 37.
	_, _, _ = setOption.Call(0, 39, 0, 0)
	_, _, _ = setOption.Call(0, 37, 0, 0)

	user32 := windows.NewLazySystemDLL("user32.dll")
	sendMessage := user32.NewProc("SendMessageTimeoutW")
	text, err := windows.UTF16PtrFromString(internetSettingsKey)
	if err == nil {
		var result uintptr
		_, _, _ = sendMessage.Call(
			0xffff, // HWND_BROADCAST
			0x001A, // WM_SETTINGCHANGE
			0,
			uintptr(unsafe.Pointer(text)),
			0x0002, // SMTO_ABORTIFHUNG
			5000,
			uintptr(unsafe.Pointer(&result)),
		)
	}
}
