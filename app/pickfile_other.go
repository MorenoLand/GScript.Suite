//go:build !js

package app

func pickJSONFile(accept string, done func(name string, data []byte)) {}

func pickFiles(accept string, multiple bool, done func([]pickedFile)) {}
