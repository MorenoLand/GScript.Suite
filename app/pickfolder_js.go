//go:build js

package app

import (
	"path"
	"strings"
	"syscall/js"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

// pickFolder loads the images and animations of a browser folder and hands its name to done.
func pickFolder(done func(dir string)) {
	doc := js.Global().Get("document")
	input := doc.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("webkitdirectory", true)
	input.Set("style", "display:none")
	doc.Get("body").Call("appendChild", input)
	var change js.Func
	change = js.FuncOf(func(this js.Value, args []js.Value) any {
		files := input.Get("files")
		left, name := files.Length(), ""
		finish := func() {
			if left == 0 {
				change.Release()
				input.Call("remove")
				done(name)
			}
		}
		for i := range files.Length() {
			file := files.Index(i)
			base := file.Get("name").String()
			name, _, _ = strings.Cut(file.Get("webkitRelativePath").String(), "/")
			switch strings.ToLower(path.Ext(base)) {
			case ".png", ".gif", ".bmp", ".jpg", ".jpeg", ".mng", ".gani", ".nw", ".wav":
				var loaded js.Func
				loaded = js.FuncOf(func(this js.Value, args []js.Value) any {
					arr := js.Global().Get("Uint8Array").New(args[0])
					data := make([]byte, arr.Length())
					js.CopyBytesToGo(data, arr)
					assets.SetCustomImage(base, data)
					left--
					loaded.Release()
					finish()
					return nil
				})
				file.Call("arrayBuffer").Call("then", loaded)
			default:
				left--
			}
		}
		finish()
		return nil
	})
	input.Set("onchange", change)
	input.Call("click")
}
