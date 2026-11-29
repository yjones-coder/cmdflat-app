package app

import (
	"errors"

	"github.com/yjones-coder/cmdflat-app/internal/flatten"
)

// MaxInputBytes is the maximum command length accepted by Flatten (1 MiB).
const MaxInputBytes = 1048576

// Clipboard writes text to a destination clipboard.
type Clipboard interface {
	WriteAll(s string) error
}

// App holds the core state and operations for the companion application.
type App struct {
	clip        Clipboard
	alwaysOnTop bool
}

// New constructs an App using clip for clipboard writes.
// It panics if clip is nil.
func New(clip Clipboard) *App {
	if clip == nil {
		panic("app: clipboard must not be nil")
	}
	return &App{clip: clip}
}

// Flatten normalises a multi-line shell command into a single line.
func (a *App) Flatten(command string) (string, error) {
	if len(command) > MaxInputBytes {
		return "", errors.New("input is larger than 1 MiB")
	}
	out, err := flatten.Flatten(command)
	if err != nil {
		return "", err
	}
	return out, nil
}

// Copy writes text to the configured clipboard without modifying it.
func (a *App) Copy(text string) error {
	return a.clip.WriteAll(text)
}

// SetAlwaysOnTop updates whether the companion window should stay on top.
func (a *App) SetAlwaysOnTop(on bool) {
	a.alwaysOnTop = on
}

// AlwaysOnTop reports whether always-on-top is currently enabled.
func (a *App) AlwaysOnTop() bool {
	return a.alwaysOnTop
}
