package app

import (
	"image"
	"runtime"

	gioapp "gioui.org/app"
	"gioui.org/io/pointer"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func (a *App) handleResize(c *ui.Context, window image.Rectangle) {
	if a.win == nil || runtime.GOOS == "js" || runtime.GOOS == "android" || runtime.GOOS == "ios" {
		return
	}
	edge := 4
	corner := 12
	scale := c.Gtx.Metric.PxPerDp
	if scale <= 0 {
		scale = 1
	}
	w := a.winW
	h := a.winH
	change := func(dw, dh int) {
		if dw == 0 && dh == 0 {
			return
		}
		nw := w + dw
		nh := h + dh
		if nw < 760 {
			nw = 760
		}
		if nh < 520 {
			nh = 520
		}
		a.win.Option(gioapp.Size(unit.Dp(float32(nw)/scale), unit.Dp(float32(nh)/scale)))
	}
	type zone struct {
		id     string
		r      image.Rectangle
		cursor pointer.Cursor
		dw, dh int
	}
	zones := []zone{
		{"rzL", image.Rect(window.Min.X, window.Min.Y+corner, window.Min.X+edge, window.Max.Y-corner), pointer.CursorColResize, -1, 0},
		{"rzR", image.Rect(window.Max.X-edge, window.Min.Y+corner, window.Max.X, window.Max.Y-corner), pointer.CursorColResize, 1, 0},
		{"rzT", image.Rect(window.Min.X+corner, window.Min.Y, window.Max.X-corner, window.Min.Y+edge), pointer.CursorRowResize, 0, -1},
		{"rzB", image.Rect(window.Min.X+corner, window.Max.Y-edge, window.Max.X-corner, window.Max.Y), pointer.CursorRowResize, 0, 1},
		{"rzTL", image.Rect(window.Min.X, window.Min.Y, window.Min.X+corner, window.Min.Y+corner), pointer.CursorNorthWestResize, -1, -1},
		{"rzTR", image.Rect(window.Max.X-corner, window.Min.Y, window.Max.X, window.Min.Y+corner), pointer.CursorNorthEastResize, 1, -1},
		{"rzBL", image.Rect(window.Min.X, window.Max.Y-corner, window.Min.X+corner, window.Max.Y), pointer.CursorSouthWestResize, -1, 1},
		{"rzBR", image.Rect(window.Max.X-corner, window.Max.Y-corner, window.Max.X, window.Max.Y), pointer.CursorSouthEastResize, 1, 1},
	}
	for _, z := range zones {
		area := a.resizeArea[z.id]
		if area == nil {
			area = &ui.PointerArea{}
			a.resizeArea[z.id] = area
		}
		info, reg := area.Update(c.Gtx, z.r, z.cursor)
		if info.Dragging {
			change(info.DragDelta.X*z.dw, info.DragDelta.Y*z.dh)
		}
		reg()
	}
}
