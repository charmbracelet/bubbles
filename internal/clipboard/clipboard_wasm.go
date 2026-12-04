//go:build js || wasip1

// Package clipboard reads and writes the system clipboard where there is one.
package clipboard

import "errors"

// errUnsupported is returned where github.com/atotto/clipboard has no
// implementation and would not compile.
var errUnsupported = errors.New("clipboard: not supported on this platform")

// ReadAll returns the text on the clipboard.
func ReadAll() (string, error) { return "", errUnsupported }

// WriteAll puts text on the clipboard.
func WriteAll(string) error { return errUnsupported }
