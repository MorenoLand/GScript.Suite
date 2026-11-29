//go:build js

package app

import "syscall/js"

// webMExportJS hands PNG frames to the browser MediaRecorder layer. It returns
// false when the host does not provide the helper.
func webMExportJS(width, height, fps int, frames [][]byte, delays []int, filename string) bool {
	fn := js.Global().Get("gsuite2RecordWebM")
	if fn.Type() != js.TypeFunction {
		return false
	}
	arr := js.Global().Get("Array").New(len(frames))
	for i, data := range frames {
		u := js.Global().Get("Uint8Array").New(len(data))
		js.CopyBytesToJS(u, data)
		arr.SetIndex(i, u)
	}
	var delayVal js.Value
	if delays != nil {
		delayVal = js.Global().Get("Array").New(len(delays))
		for i, d := range delays {
			delayVal.SetIndex(i, d)
		}
	} else {
		delayVal = js.Null()
	}
	fn.Invoke(width, height, fps, arr, delayVal, filename)
	return true
}

func init() {
	js.Global().Set("gsuite2WebMDone", js.FuncOf(func(this js.Value, args []js.Value) any {
		if currentApp == nil {
			return nil
		}
		ok := len(args) > 0 && args[0].Truthy()
		msg := ""
		if len(args) > 1 {
			msg = args[1].String()
		}
		a := currentApp
		target := a.webmTarget
		a.queueUI(func() {
			if ok {
				a.status = "Exported " + msg
				a.peStatus = "Saved " + msg
				if target == 1 {
					a.showParticleExp = false
					a.peBusy = false
				}
				if target == 2 {
					a.geStatus = "Saved " + msg
					a.geBusy = false
				}
			} else {
				a.status = "WebM export failed: " + msg
				a.peStatus = "WebM export failed: " + msg
				if target == 1 {
					a.peBusy = false
				}
				if target == 2 {
					a.geStatus = "WebM export failed: " + msg
					a.geBusy = false
				}
			}
			a.webmTarget = 0
			a.win.Invalidate()
		})
		return nil
	}))
}
