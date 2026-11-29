package app

import (
	"io"
	"os"

	"gioui.org/x/explorer"
	"github.com/ncruces/zenity"
)

// chooseFile follows shortcuts, which the explorer package's Windows dialog returns as files.
func chooseFile(_ *explorer.Explorer, extensions ...string) (io.ReadCloser, error) {
	patterns := make([]string, len(extensions))
	for i, ext := range extensions {
		patterns[i] = "*" + ext
	}
	name, err := zenity.SelectFile(zenity.FileFilters{{Name: "Supported files", Patterns: patterns, CaseFold: true}})
	if err != nil {
		return nil, err
	}
	return os.Open(name)
}
