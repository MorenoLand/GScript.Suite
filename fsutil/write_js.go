//go:build js && wasm

package fsutil

import (
	"path/filepath"
	"syscall/js"
)

// WriteFile downloads data in the browser.
func WriteFile(path string, data []byte) error {
	uint8 := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(uint8, data)
	blob := js.Global().Get("Blob").New([]any{uint8}, map[string]any{"type": "application/octet-stream"})
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	doc := js.Global().Get("document")
	a := doc.Call("createElement", "a")
	a.Set("href", url)
	a.Set("download", filepath.Base(path))
	doc.Get("body").Call("appendChild", a)
	a.Call("click")
	a.Call("remove")
	js.Global().Get("URL").Call("revokeObjectURL", url)
	return nil
}
