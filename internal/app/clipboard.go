package app

import "github.com/atotto/clipboard"

// SystemClipboard implements Clipboard using the operating system clipboard.
type SystemClipboard struct{}

// WriteAll writes s to the operating system clipboard.
func (SystemClipboard) WriteAll(s string) error {
	return clipboard.WriteAll(s)
}
