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
		// Transparent: the page draws a rounded panel inside a gutter where the score glow spills
		// out; the OS backdrop (Acrylic / blur-behind / vibrancy) gives the frosted glass.
		BackgroundColour:  &options.RGBA{R: 245, G: 245, B: 247, A: 0},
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
			WindowIsTranslucent:  true,  // Win11 22H2+: Acrylic; older (Win10): DWM blur-behind
			BackdropType:         windows.Acrylic,
			Theme:                windows.SystemDefault,
		},
		Mac: &mac.Options{
			TitleBar:             mac.TitleBarHiddenInset(),
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true,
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
