//go:build !windows

package app

import (
	"io"

	"gioui.org/x/explorer"
)

func chooseFile(ex *explorer.Explorer, extensions ...string) (io.ReadCloser, error) {
	return ex.ChooseFile(extensions...)
}
