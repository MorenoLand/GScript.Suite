//go:build !js

package app

func pickFolder(done func(dir string)) { chooseFolder("Select Working Directory", done) }
