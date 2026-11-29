//go:build js

package app

import (
	"image"
	"math"
	"syscall/js"

	"gioui.org/io/key"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

// Browser keyboard bridge: Gio's hidden textarea focus is not stable across all
// WASM hosts, so short-cut keys are also delivered directly.
func init() {
	js.Global().Set("gsuite2Key", js.FuncOf(func(this js.Value, args []js.Value) any {
		if currentApp == nil || len(args) == 0 {
			return nil
		}
		var name key.Name
		switch args[0].String() {
		case "DebugOverlay":
			currentApp.togglePerfOverlay()
			return nil
		case "Escape":
			name = key.NameEscape
		case "F1":
			name = key.NameF1
		case "F4":
			name = key.NameF4
		case "ArrowLeft":
			name = key.NameLeftArrow
		case "ArrowRight":
			name = key.NameRightArrow
		case "ArrowUp":
			name = key.NameUpArrow
		case "ArrowDown":
			name = key.NameDownArrow
		case "Delete":
			name = key.NameDeleteForward
		}
		if name == "" {
			return nil
		}
		state := key.Press
		if len(args) > 1 && args[1].String() == "up" {
			state = key.Release
		}
		currentApp.handleKey(key.Event{Name: name, State: state})
		currentApp.win.Invalidate()
		return nil
	}))
	js.Global().Set("gsuite2Wheel", js.FuncOf(func(this js.Value, args []js.Value) any {
		if currentApp == nil || len(args) < 3 {
			return nil
		}
		currentApp.handleBrowserWheel(int(args[0].Float()), int(args[1].Float()), args[2].Float())
		currentApp.win.Invalidate()
		return nil
	}))
}

func (a *App) handleBrowserWheel(x, y int, dy float64) {
	pos := image.Pt(x, y)
	a.wheelX, a.wheelY = x, y
	a.wheelDy = dy
	if a.showDefaults {
		a.debugScroll++
		if pos.In(a.defaultArea) {
			a.defaultScroll.Offset += int(dy)
			if a.defaultScroll.Offset < 0 {
				a.defaultScroll.Offset = 0
			}
			if a.defaultScroll.Offset > a.defaultMax {
				a.defaultScroll.Offset = a.defaultMax
			}
		}
		return
	}
	if a.showOpen {
		if pos.In(a.openArea) {
			a.openScroll.Offset += int(dy)
			if a.openScroll.Offset < 0 {
				a.openScroll.Offset = 0
			}
			if a.openScroll.Offset > a.openMax {
				a.openScroll.Offset = a.openMax
			}
		}
		return
	}
	if a.showSettings || a.showAbout || a.showGmap || a.showSaveAs || a.showNewFile || a.showObject || a.npcModal != nil || a.cssEditor != nil || a.tsDlg != nil {
		return
	}
	if a.active < 0 || a.active >= len(a.docs) {
		return
	}
	delta := 0
	if dy > 0 {
		delta = -1
	} else if dy < 0 {
		delta = 1
	}
	if delta == 0 {
		return
	}
	rects := ui.DebugRects()
	in := func(name string) (image.Rectangle, bool) {
		r, ok := rects[name]
		if !ok {
			return image.Rectangle{}, false
		}
		rr := image.Rect(r[0], r[1], r[2], r[3])
		return rr, image.Pt(x, y).In(rr)
	}
	switch a.docs[a.active].Kind {
	case KindLevel:
		if ed := a.activeLevel(); ed != nil {
			if r, ok := in("canvas"); ok {
				ed.ZoomAt(delta, x-r.Min.X, y-r.Min.Y)
				return
			}
			if _, ok := in("right.content"); ok {
				if a.rightTab == 3 {
					a.layersScroll.Offset += int(dy)
					if a.layersScroll.Offset < 0 {
						a.layersScroll.Offset = 0
					}
					if a.layersScroll.Offset > a.layersMax {
						a.layersScroll.Offset = a.layersMax
					}
					return
				}
				a.tilesetScroll += int(dy)
				if a.tilesetScroll < 0 {
					a.tilesetScroll = 0
				}
				return
			}
		}
	case KindSetshape:
		if r, ok := in("setshape.grid"); ok {
			_ = r
			s := &a.tool.setshape
			zoom := s.Zoom
			if zoom <= 0 {
				zoom = 1
			}
			if delta < 0 {
				zoom *= 1.1
			} else {
				zoom *= 0.9
			}
			s.Zoom = math.Max(0.25, math.Min(32, zoom))
			return
		}
	case KindLevelGen:
		if r, ok := in("levelgen.canvas"); ok {
			a.tool.levelGen.stepZoom(delta, float64(x-r.Min.X), float64(y-r.Min.Y))
			return
		}
	case KindGani:
		if r, ok := in("gani.canvas"); ok {
			if _, gv, _ := a.activeGani(); gv != nil {
				gv.zoomStep(delta, image.Pt(int(x)-(r.Min.X+r.Max.X)/2, int(y)-(r.Min.Y+r.Max.Y)/2))
			}
			return
		}
	case KindParticle:
		if r, ok := in("particle.view"); ok {
			a.tool.particle.zoomAt(float64(x-r.Min.X)-float64(r.Dx())/2, float64(y-r.Min.Y)-float64(r.Dy())/2, -delta)
			return
		}
	}
}
