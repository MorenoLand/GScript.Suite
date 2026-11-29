package ui

import (
	"image"
	"image/color"

	"gioui.org/io/pointer"
)

// SliderTall draws the reference timeline slider: an 8px sunken track with a
// 16x24 dark thumb, matching the old CSS thumb rather than the compact 12x16
// thumb used by the level/zoom sliders.
func (c *Context) SliderTall(st *SliderState, r image.Rectangle, value, minV, maxV float64) float64 {
	if maxV <= minV {
		return value
	}
	info, register := st.Area.Update(c.Gtx, r, pointer.CursorPointer)
	if info.Pressed {
		st.Drag = true
	}
	if info.Released {
		st.Drag = false
	}
	if st.Drag && info.Position.X >= 0 {
		f := float64(info.Position.X) / float64(max(1, r.Dx()))
		if f < 0 {
			f = 0
		}
		if f > 1 {
			f = 1
		}
		value = minV + f*(maxV-minV)
	}
	track := image.Rect(r.Min.X, r.Min.Y+r.Dy()/2-4, r.Max.X, r.Min.Y+r.Dy()/2+4)
	Sunken(c.Gtx.Ops, track, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
	f := (value - minV) / (maxV - minV)
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	thumbX := track.Min.X + int(f*float64(track.Dx()-16))
	thumb := image.Rect(thumbX, r.Min.Y+r.Dy()/2-12, thumbX+16, r.Min.Y+r.Dy()/2+12)
	Raised(c.Gtx.Ops, thumb, color.NRGBA{R: 0x2b, G: 0x2d, B: 0x31, A: 0xff}, color.NRGBA{R: 0x40, G: 0x42, B: 0x48, A: 0xff}, c.Th.Border)
	if info.Hover || st.Drag {
		Stroke(c.Gtx.Ops, thumb, 1, c.Th.Accent)
	}
	register()
	return value
}
