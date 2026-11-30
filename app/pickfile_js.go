//go:build js

package app

import (
	"slices"
	"syscall/js"
)

func pickJSONFile(accept string, done func(name string, data []byte)) {
	pickFiles(accept, false, func(files []pickedFile) { done(files[0].name, files[0].data) })
}

// pickFiles shows the browser file picker and delivers the chosen files together, in selection order.
func pickFiles(accept string, multiple bool, done func([]pickedFile)) {
	doc := js.Global().Get("document")
	input := doc.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("accept", accept)
	input.Set("multiple", multiple)
	input.Set("style", "display:none")
	doc.Get("body").Call("appendChild", input)
	var change js.Func
	change = js.FuncOf(func(this js.Value, args []js.Value) any {
		files := input.Get("files")
		count := files.Length()
		if count == 0 {
			change.Release()
			input.Call("remove")
			return nil
		}
		picked, pending := make([]pickedFile, count), count
		for i := range count {
			file := files.Index(i)
			reader := js.Global().Get("FileReader").New()
			var loaded js.Func
			loaded = js.FuncOf(func(this js.Value, args []js.Value) any {
				if result := reader.Get("result"); result.Truthy() {
					arr := js.Global().Get("Uint8Array").New(result)
					buf := make([]byte, arr.Length())
					js.CopyBytesToGo(buf, arr)
					picked[i] = pickedFile{file.Get("name").String(), buf}
				}
				loaded.Release()
				if pending--; pending == 0 {
					change.Release()
					input.Call("remove")
					if picked = slices.DeleteFunc(picked, func(f pickedFile) bool { return f.name == "" }); len(picked) > 0 {
						done(picked)
					}
				}
				return nil
			})
			reader.Set("onloadend", loaded)
			reader.Call("readAsArrayBuffer", file)
		}
		return nil
	})
	input.Set("onchange", change)
	input.Call("click")
}
