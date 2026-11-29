package ui

import (
	"image"
	"sync"
)

// Layout introspection used by the WASM parity harness. Every control with a
// stable ButtonState name records its last layout rectangle; the browser can
// read the map through window.gsuite2Layout().
var (
	debugMu    sync.Mutex
	debugRects = map[string][4]int{}
)

// MarkRect records a named layout rectangle for the parity harness.
func MarkRect(name string, r image.Rectangle) {
	if name == "" {
		return
	}
	debugMu.Lock()
	debugRects[name] = [4]int{r.Min.X, r.Min.Y, r.Max.X, r.Max.Y}
	debugMu.Unlock()
}

// ResetDebugRects clears the per-frame layout records.
func ResetDebugRects() {
	debugMu.Lock()
	clear(debugRects)
	debugMu.Unlock()
}

// DebugRects returns a copy of the current layout records.
func DebugRects() map[string][4]int {
	debugMu.Lock()
	defer debugMu.Unlock()
	out := make(map[string][4]int, len(debugRects))
	for k, v := range debugRects {
		out[k] = v
	}
	return out
}
