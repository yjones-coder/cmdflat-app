//go:build wails

package main

import (
	"context"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/yjones-coder/cmdflat-app/internal/app"
)

// App wraps internal/app for the Wails desktop window.
type App struct {
	ctx   context.Context
	inner *app.App
}

// NewApp constructs an App backed by the system clipboard.
func NewApp() *App {
	return &App{
		inner: app.New(app.SystemClipboard{}),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Flatten normalises a multi-line shell command into a single line.
func (a *App) Flatten(command string) (string, error) {
	return a.inner.Flatten(command)
}

// Copy writes text to the system clipboard.
func (a *App) Copy(text string) error {
	return a.inner.Copy(text)
}

// SetAlwaysOnTop updates whether the window stays above other windows.
func (a *App) SetAlwaysOnTop(on bool) {
	a.inner.SetAlwaysOnTop(on)
	if a.ctx != nil {
		runtime.WindowSetAlwaysOnTop(a.ctx, on)
	}
}
