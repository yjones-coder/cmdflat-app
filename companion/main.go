//go:build wails

package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/yjones-coder/cmdflat-app/internal/cli"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	if len(os.Args) > 1 {
		cli.HelpText = `cmdflat flattens a multi-line shell command into one line.

Usage:
  cmdflat                     Open the cmdflat window
  cmdflat flatten [command]   Flatten a command from an argument, or from stdin
  cmdflat --help              Show this help
`
		os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
	}

	app := NewApp()

	err := wails.Run(&options.App{
		Title:                            "cmdflat",
		Width:                            520,
		Height:                           560,
		MinWidth:                         400,
		MinHeight:                        400,
		DisableResize:                    false,
		AlwaysOnTop:                      false,
		EnableFraudulentWebsiteDetection: false,
		EnableDefaultContextMenu:         true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewBrowserPath: "",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
