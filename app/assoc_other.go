//go:build !windows

package app

import "fmt"

func registerFileAssociations() (string, error) {
	return "", fmt.Errorf("file associations are only supported on Windows")
}
