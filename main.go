package main

import (
	"embed"

	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"systemtracker/internal/gpujobs"
	"systemtracker/internal/services"
	"systemtracker/internal/terminal"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[services.LogEvent]("service:log")
	application.RegisterEvent[services.StatusEvent]("service:status")
	application.RegisterEvent[terminal.Event]("terminal:output")
	application.RegisterEvent[gpujobs.GPUStatus]("gpu:status")
}

func main() {
	appService := NewAppService()

	app := application.New(application.Options{
		Name:        "SystemTracker",
		Description: "Native service HUD for local and remote long-running jobs",
		Services: []application.Service{
			application.NewService(appService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "SystemTracker",
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		Width:            1440,
		Height:           940,
		MinWidth:         1080,
		MinHeight:        720,
		BackgroundColour: application.NewRGB(248, 246, 235),
		URL:              "/",
	})

	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
