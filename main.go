package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:             "LumaIP",
		Width:             430,
		Height:            640,
		MinWidth:          390,
		MinHeight:         540,
		MaxWidth:          560,
		MaxHeight:         820,
		DisableResize:     false,
		Frameless:         true,
		HideWindowOnClose: true,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "top.workstudioai.prismip.single-instance",
			OnSecondInstanceLaunch: func(secondInstanceData options.SecondInstanceData) {
				app.ShowWindow()
			},
		},
		// Transparent: the page draws a see-through rounded panel inside a gutter where the score
		// glow feathers out onto the desktop. Opacity is a Preferences setting.
		BackgroundColour: &options.RGBA{R: 245, G: 245, B: 247, A: 0},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:     app.startup,
		OnBeforeClose: app.beforeClose,
		OnShutdown:    app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true, // per-pixel transparency (no redirection bitmap)
			BackdropType:         windows.None,
			// No DWM shadow/border/rounding: the page draws its own panel, and winfx.ClearChrome
			// removes what DWM still adds, so the gutter around the panel shows the desktop.
			DisableFramelessWindowDecorations: true,
			Theme:                             windows.SystemDefault,
		},
		Mac: &mac.Options{
			TitleBar:             mac.TitleBarHiddenInset(),
			WebviewIsTransparent: true,
			WindowIsTranslucent:  false, // clear, not vibrancy: the desktop shows through as-is
			About: &mac.AboutInfo{
				Title:   "LumaIP",
				Message: "极简跨平台代理安全与 AI 环境监测伴侣 · 免费开源",
			},
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
