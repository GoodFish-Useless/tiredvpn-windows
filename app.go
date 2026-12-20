package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tiredvpn/tiredvpn/internal/windowsapp"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctrl     *windowsapp.Controller
	ctx      context.Context
	quitting atomic.Bool

	trayReady      atomic.Bool
	trayMu         sync.Mutex
	trayToggleItem interface {
		SetTitle(string)
		Click(func())
	}
}

func NewApp(ctrl *windowsapp.Controller) *App {
	return &App{ctrl: ctrl}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.startTray()
	go func() {
		time.Sleep(900 * time.Millisecond)
		if a.trayReady.Load() {
			// Auto-start with --minimized stays hidden in the tray. If the
			// tray could not start, show the window instead of running blind.
		} else {
			runtime.WindowShow(ctx)
		}
		st := a.ctrl.GetState()
		if st.Settings.AutoConnect && len(st.Profiles) > 0 {
			if err := a.ctrl.Start(""); err != nil {
				a.emitToast("自动连接失败：" + err.Error())
			}
		}
	}()
}

func (a *App) beforeClose(ctx context.Context) bool {
	if a.quitting.Load() {
		a.ctrl.Shutdown()
		return false
	}
	st := a.ctrl.GetState()
	if st.Settings.CloseToTray && a.trayReady.Load() {
		runtime.WindowHide(ctx)
		return true
	}
	a.quitting.Store(true)
	a.ctrl.Shutdown()
	return false
}

func (a *App) shutdown(ctx context.Context) {
	a.trayReady.Store(false)
	systrayQuit()
	a.ctrl.Shutdown()
}

func (a *App) showFromSecondInstance() {
	if a.ctx == nil {
		return
	}
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
}

func (a *App) GetState() windowsapp.RuntimeState {
	return a.ctrl.GetState()
}

func (a *App) GetLogs() []windowsapp.LogEntry {
	return a.ctrl.GetLogs()
}

func (a *App) ClearLogs() {
	a.ctrl.ClearLogs()
}

func (a *App) Start(profileID string) error {
	return a.ctrl.Start(profileID)
}

func (a *App) Stop() error {
	return a.ctrl.Stop()
}

func (a *App) AddProfile(input windowsapp.ProfileInput) (windowsapp.Profile, error) {
	return a.ctrl.AddProfile(input)
}

func (a *App) UpdateProfile(id string, input windowsapp.ProfileInput) (windowsapp.Profile, error) {
	return a.ctrl.UpdateProfile(id, input)
}

func (a *App) DeleteProfile(id string) error {
	return a.ctrl.DeleteProfile(id)
}

func (a *App) SelectProfile(id string) error {
	return a.ctrl.SelectProfile(id)
}

func (a *App) ImportConnectionURL(raw string) (windowsapp.Profile, error) {
	return a.ctrl.ImportConnectionURL(raw)
}

func (a *App) ExportConnectionURL(id string) (string, error) {
	return a.ctrl.ExportConnectionURL(id)
}

func (a *App) SetSystemProxyEnabled(enabled bool) error {
	return a.ctrl.SetSystemProxyEnabled(enabled)
}

func (a *App) SetTunMode(enabled bool) error {
	return a.ctrl.SetTunMode(enabled)
}

func (a *App) UpdateSettings(next windowsapp.Settings) (windowsapp.Settings, error) {
	return a.ctrl.UpdateSettings(next)
}

func (a *App) RefreshExitIP() (string, error) {
	return a.ctrl.RefreshExitIP()
}

func (a *App) CopyText(text string) error {
	runtime.ClipboardSetText(a.ctx, text)
	return nil
}

func (a *App) OpenExternal(url string) error {
	u := strings.TrimSpace(strings.ToLower(url))
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
		return fmt.Errorf("only http(s) links can be opened")
	}
	runtime.BrowserOpenURL(a.ctx, url)
	return nil
}

func (a *App) ExportLogs() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application is not ready")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "导出 TiredVPN 日志",
		DefaultFilename: "tiredvpn-logs-" + time.Now().Format("20060102-150405") + ".txt",
		Filters:         []runtime.FileFilter{{DisplayName: "文本文件 (*.txt)", Pattern: "*.txt"}},
	})
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(path) == "" {
		return "", nil
	}
	var b strings.Builder
	for _, entry := range a.ctrl.GetLogs() {
		fmt.Fprintf(&b, "%s %-5s %s\r\n", entry.Time, strings.ToUpper(entry.Level), entry.Message)
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func (a *App) GetDataDir() string {
	return a.ctrl.GetState().DataDir
}

func (a *App) OpenDataDir() error {
	return openFolder(a.ctrl.GetState().DataDir)
}

func (a *App) RelaunchAsAdmin() error {
	if a.quitting.Load() {
		return nil
	}
	if err := a.ctrl.Stop(); err != nil {
		// Relaunching is still worthwhile: the old process is about to exit
		// and its TUN adapter/routes are cleaned up on process exit.
	}
	if err := relaunchElevated(); err != nil {
		return err
	}
	a.quitting.Store(true)
	if a.ctx != nil {
		go func() {
			time.Sleep(300 * time.Millisecond)
			a.ctrl.Shutdown()
			runtime.Quit(a.ctx)
		}()
	}
	return nil
}
