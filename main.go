package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:  "LocalShare · 局域网文件分享",
		Width:  840,
		Height: 1100,
		MinWidth:  720,
		MinHeight: 900,
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true, // 启用 Wails 原生文件拖放，回调返回真实绝对路径
			DisableWebViewDrop: true, // 禁用 WebView 默认 HTML5 拖放，避免拖入文件被浏览器直接打开
			CSSDropProperty:    "--localshare-drag",
			CSSDropValue:       "1",
		},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 238, G: 241, B: 247, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
