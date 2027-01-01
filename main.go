package main

import (
	"context"
	"embed"
	"os"
	"strings"

	"WinKit/services"
	"WinKit/utils"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

func findWinkitArg(args []string) string {
	for _, a := range args {
		if strings.HasSuffix(strings.ToLower(strings.Trim(a, `"`)), ".winkit") {
			return strings.Trim(a, `"`)
		}
	}
	return ""
}

func main() {
	app := NewApp()
	if p := findWinkitArg(os.Args[1:]); p != "" {
		services.SetPendingWinkitFile(p)
	}

	webviewData := utils.WebViewDataDir()

	err := wails.Run(&options.App{
		Title:  "WinKit",
		Width:  1400,
		Height: 880,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		Frameless: true, // 无边框窗口
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "WinKit-SingleInstance-9A4E2F10-6C3B-4B8A-9F1D-2E7C5A8B3D01",
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				if app.ctx != nil {
					runtime.WindowUnminimise(app.ctx)
					runtime.Show(app.ctx)
					if p := findWinkitArg(data.Args); p != "" {
						if decoded, err := services.ReadAndDecodeWinkitFile(p); err == nil && decoded != "" {
							runtime.EventsEmit(app.ctx, "winkit:run-workflow", decoded)
						}
					}
				}
			},
		},
		Windows: &windows.Options{
			WebviewUserDataPath:  webviewData,  // 避免 WebView2 在 %APPDATA% 下按 exe 名建数据目录
			WebviewIsTransparent: true,         // WebView2 透明背景
			WindowIsTranslucent:  true,         // 窗口半透明
			BackdropType:         windows.Mica, // 亚克力毛玻璃效果
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("错误:", err.Error())
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}
