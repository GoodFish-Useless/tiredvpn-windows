//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/energye/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed build/windows/icon.ico
var trayIconBytes []byte

func (a *App) startTray() {
	go systray.Run(func() {
		systray.SetIcon(trayIconBytes)
		systray.SetTitle("")
		systray.SetTooltip("TiredVPN · 正在启动")
		systray.SetOnClick(func(systray.IMenu) { a.showMainWindow() })
		systray.SetOnDClick(func(systray.IMenu) { a.showMainWindow() })

		showItem := systray.AddMenuItem("显示 TiredVPN", "显示主窗口")
		showItem.Click(func() { a.showMainWindow() })

		a.trayMu.Lock()
		a.trayToggleItem = systray.AddMenuItem("连接", "连接或断开当前配置")
		toggle := a.trayToggleItem
		a.trayMu.Unlock()
		toggle.Click(func() { go a.trayToggleConnection() })

		systray.AddSeparator()
		quitItem := systray.AddMenuItem("退出 TiredVPN", "退出并恢复系统代理")
		quitItem.Click(func() { a.quitFromTray() })

		a.trayReady.Store(true)
		go a.trayLoop()
	}, func() {
		a.trayReady.Store(false)
	})
}

func (a *App) trayLoop() {
	ticker := time.NewTicker(900 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		if a.quitting.Load() {
			return
		}
		st := a.ctrl.GetState()
		status := "未连接"
		switch st.Status {
		case "connected":
			status = "已连接"
			if st.ExitIP != "" {
				status += " · " + st.ExitIP
			}
		case "connecting":
			status = "正在连接…"
		case "stopping":
			status = "正在断开…"
		case "error":
			status = "连接出错"
		}
		systray.SetTooltip("TiredVPN · " + status)
		a.trayMu.Lock()
		item := a.trayToggleItem
		a.trayMu.Unlock()
		if item != nil {
			if st.Running {
				item.SetTitle("断开连接")
			} else {
				item.SetTitle("连接")
			}
		}
	}
}

func (a *App) trayToggleConnection() {
	st := a.ctrl.GetState()
	var err error
	if st.Running {
		err = a.ctrl.Stop()
	} else {
		err = a.ctrl.Start("")
	}
	if err != nil {
		a.showMainWindow()
		a.emitToast(err.Error())
	}
}

func (a *App) showMainWindow() {
	if a.ctx == nil {
		return
	}
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
}

func (a *App) quitFromTray() {
	a.quitting.Store(true)
	if a.ctx != nil {
		runtime.Quit(a.ctx)
		return
	}
	a.ctrl.Shutdown()
	systray.Quit()
}

func (a *App) emitToast(message string) {
	if a.ctx == nil {
		return
	}
	runtime.EventsEmit(a.ctx, "tiredvpn:toast", fmt.Sprint(message))
}

func systrayQuit() {
	systray.Quit()
}
