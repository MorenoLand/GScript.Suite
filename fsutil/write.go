//go:build !js

// Package fsutil provides platform file writes.
package fsutil

import "os"

// WriteFile writes data to path on desktop platforms.
func WriteFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o644)
}
