package app

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

// dropdownButton draws a select-style field backed by a real popup list. The
// list is painted last by drawDropdownOverlay, so it is never clipped by the
// panel that owns the field.
func (a *App) dropdownButton(c *ui.Context, id string, r image.Rectangle, value string, items []string, sel int, pick func(int)) {
	a.dropdownTrig = append(a.dropdownTrig, r)
	ui.MarkRect("dd:"+id, r)
	ui.Fill(c.Ops(), r, c.Th.InputBg)
	ui.Stroke(c.Ops(), r, 1, c.Th.BorderHover)
	c.TextMid(image.Rect(r.Min.X+8, r.Min.Y, r.Max.X-24, r.Max.Y), value, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	ui.DrawIcon(c.Ops(), a.icon("chevron-down", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}), image.Rect(r.Max.X-20, r.Min.Y+(r.Dy()-16)/2, r.Max.X-4, r.Min.Y+(r.Dy()-16)/2+16))
	info, reg := a.area(id).Update(c.Gtx, r, pointer.CursorPointer)
	reg()
	if info.Clicked {
		if a.dropdownID == id {
			a.dropdownID = ""
			return
		}
		a.menu = ""
		a.dropdownID = id
		a.dropdownItems = append([]string(nil), items...)
		a.dropdownSel = sel
		a.dropdownPick = pick
		h := 4 + len(items)*24
		y := r.Max.Y
		if y+h > a.winH-8 {
			y = r.Min.Y - h
		}
		a.dropdownPos = image.Rect(r.Min.X, y, r.Max.X, y+h)
	}
}

type hSpan struct{ x1, x2 int }

func subtractSpans(spans []hSpan, x1, x2 int) []hSpan {
	out := spans[:0]
	for _, s := range spans {
		if x2 <= s.x1 || x1 >= s.x2 {
			out = append(out, s)
			continue
		}
		if x1 > s.x1 {
			out = append(out, hSpan{s.x1, x1})
		}
		if x2 < s.x2 {
			out = append(out, hSpan{x2, s.x2})
		}
	}
	return out
}

// outsideClick reports a click outside target. Extra rectangles are excluded so
// other triggers can receive their own clicks while a popup is open.
func (a *App) outsideClick(c *ui.Context, window, target image.Rectangle, id string, extra []image.Rectangle) bool {
	ex := make([]image.Rectangle, 0, 1+len(extra))
	ex = append(ex, target)
	for _, r := range extra {
		if r.Overlaps(window) {
			ex = append(ex, r)
		}
	}
	const band = 16
	for y := window.Min.Y; y < window.Max.Y; y += band {
		y2 := min(y+band, window.Max.Y)
		spans := []hSpan{{window.Min.X, window.Max.X}}
		for _, r := range ex {
			if r.Max.Y <= y || r.Min.Y >= y2 {
				continue
			}
			spans = subtractSpans(spans, r.Min.X, r.Max.X)
		}
		for _, s := range spans {
			if s.x2 <= s.x1 {
				continue
			}
			rr := image.Rect(s.x1, y, s.x2, y2)
			info, reg := a.area(fmt.Sprintf("%s:%d:%d", id, y, s.x1)).Update(c.Gtx, rr, pointer.CursorDefault)
			reg()
			if info.Clicked {
				return true
			}
		}
	}
	return false
}

func (a *App) drawDropdownOverlay(c *ui.Context, window image.Rectangle) {
	if a.dropdownID == "" {
		return
	}
	if a.dropdownID != a.dropdownSeen {
		a.dropdownSeen = a.dropdownID
		a.dropdownFrame = a.frameNo
	}
	if a.dropdownFrame != a.frameNo && a.outsideClick(c, window, a.dropdownPos, "dropdownCatcher", a.dropdownTrig) {
		a.dropdownID = ""
		return
	}
	r := a.dropdownPos
	ui.MarkRect("dropdown.list", r)
	ui.Shadow(c.Ops(), r, c.Th)
	ui.Fill(c.Ops(), r, c.Th.MenuBg)
	ui.Stroke(c.Ops(), r, 1, c.Th.BorderHover)
	info, register := a.area("dropdownList").Update(c.Gtx, r, pointer.CursorDefault)
	register()
	mouse := info.Position.Add(r.Min)
	y := r.Min.Y + 2
	for i, item := range a.dropdownItems {
		ir := image.Rect(r.Min.X+1, y, r.Max.X-1, y+24)
		hover := info.Hover && mouse.In(ir)
		if i == a.dropdownSel || hover {
			ui.Fill(c.Ops(), ir, c.Th.MenuHover)
		}
		c.TextMid(image.Rect(ir.Min.X+8, ir.Min.Y, ir.Max.X-8, ir.Max.Y), item, c.Metrics.BodySize, c.Th.MenuText, ui.AlignStart)
		if hover && info.Clicked {
			if a.dropdownPick != nil {
				a.dropdownPick(i)
			}
			a.dropdownID = ""
			return
		}
		y += 24
	}
}
