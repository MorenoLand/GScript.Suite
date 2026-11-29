//go:build !js

package app

func webMExportJS(width, height, fps int, frames [][]byte, delays []int, filename string) bool {
	return false
}
