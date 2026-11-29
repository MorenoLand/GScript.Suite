package assets

import "embed"

// The data tree is embedded so a single executable is a complete install, which the updater replaces in place.
//
//go:embed all:data
var embedded embed.FS
