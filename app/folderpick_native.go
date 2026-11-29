//go:build !js

package app

import "github.com/ncruces/zenity"

func chooseFolder(title string, done func(dir string)) {
	go func() {
		dir, err := zenity.SelectFile(zenity.Directory(), zenity.Title(title))
		if err != nil {
			dir = ""
		}
		done(dir)
	}()
}
