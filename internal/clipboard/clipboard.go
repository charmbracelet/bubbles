//go:build !js && !wasip1

// Package clipboard reads and writes the system clipboard where there is one.
package clipboard

import "github.com/atotto/clipboard"

// ReadAll returns the text on the clipboard.
func ReadAll() (string, error) { return clipboard.ReadAll() } //nolint:wrapcheck

// WriteAll puts text on the clipboard.
func WriteAll(text string) error { return clipboard.WriteAll(text) } //nolint:wrapcheck
