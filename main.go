package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/tiredvpn/tiredvpn/internal/windowsapp"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	minimized := hasArg("--minimized")
	ctrl, err := windowsapp.NewController("", "1.11.10")
	if err != nil {
		log.Printf("TiredVPN: failed to initialise: %v", err)
		return
	}
	app := NewApp(ctrl)

	err = wails.Run(&options.App{
		Title:       "TiredVPN",
		Width:       1360,
		Height:      860,
		MinWidth:    1040,
		MinHeight:   700,
		StartHidden: minimized,
		BackgroundColour: &options.RGBA{
			R: 11, G: 12, B: 17, A: 1,
		},
		AssetServer:              &assetserver.Options{Assets: assets},
		OnStartup:                app.startup,
		OnBeforeClose:            app.beforeClose,
		OnShutdown:               app.shutdown,
		Bind:                     []interface{}{app},
		EnableDefaultContextMenu: false,
		Windows: &windows.Options{
			Theme:                windows.Dark,
			DisableWindowIcon:    false,
			IsZoomControlEnabled: false,
			WebviewUserDataPath:  filepath.Join(ctrl.DataDir(), "WebView2"),
			BackdropType:         windows.None,
			DLLSearchPaths:       windows.DLLSearchApplicationDir | windows.DLLSearchSystem32,
		},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "tiredvpn-windows-desktop",
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				app.showFromSecondInstance()
			},
		},
	})
	if err != nil {
		log.Printf("TiredVPN: wails runtime error: %v", err)
	}
}

func hasArg(want string) bool {
	for _, arg := range os.Args[1:] {
		if strings.EqualFold(strings.TrimSpace(arg), want) {
			return true
		}
	}
	return false
}
