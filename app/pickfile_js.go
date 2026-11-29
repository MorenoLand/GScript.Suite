//go:build js

package app

import "syscall/js"

func pickJSONFile(accept string, done func(name string, data []byte)) {
	doc := js.Global().Get("document")
	input := doc.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("accept", accept)
	input.Set("style", "display:none")
	doc.Get("body").Call("appendChild", input)
	var change js.Func
	change = js.FuncOf(func(this js.Value, args []js.Value) any {
		files := input.Get("files")
		if files.Length() == 0 {
			change.Release()
			input.Call("remove")
			return nil
		}
		file := files.Index(0)
		reader := js.Global().Get("FileReader").New()
		var loaded js.Func
		loaded = js.FuncOf(func(this js.Value, args []js.Value) any {
			arr := js.Global().Get("Uint8Array").New(reader.Get("result"))
			buf := make([]byte, arr.Length())
			js.CopyBytesToGo(buf, arr)
			done(file.Get("name").String(), buf)
			loaded.Release()
			change.Release()
			input.Call("remove")
			return nil
		})
		reader.Set("onload", loaded)
		reader.Call("readAsArrayBuffer", file)
		return nil
	})
	input.Set("onchange", change)
	input.Call("click")
}
