//go:build js

package app

import "errors"

func (a *App) latestVersion() (string, error) { return "", nil }

func (a *App) downloadUpdate() error {
	return errors.New("the browser version updates when the page is loaded")
}
