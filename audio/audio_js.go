//go:build js

package audio

import "syscall/js"

func play(data []byte, rate float64) {
	arr := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(arr, data)
	blob := js.Global().Get("Blob").New([]any{arr}, map[string]any{"type": "audio/wav"})
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	a := js.Global().Get("Audio").New(url)
	if rate > 0 && rate != 1 {
		a.Set("playbackRate", rate)
	}
	a.Call("play")
}
