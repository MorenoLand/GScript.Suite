package ui

import (
	"image"
	"image/color"

	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

var tooltip struct {
	text string
	at   image.Point
}

// Tooltip queues the floating hint for this frame at the pointer position.
func Tooltip(text string, at image.Point) { tooltip.text, tooltip.at = text, at }

func (c *Context) DrawTooltip(window image.Rectangle) {
	text, at := tooltip.text, tooltip.at
	if tooltip.text = ""; text == "" {
		return
	}
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	size := c.Fonts.Measure(c.Gtx, text, 11, c.Metrics.FontName, dp(284), AlignStart).Add(image.Pt(dp(18), dp(8)))
	p := image.Pt(at.X-size.X/2, at.Y-size.Y-dp(12))
	if p.Y < window.Min.Y+4 {
		if p = at.Add(image.Pt(dp(18), dp(6))); p.X+size.X > window.Max.X-4 {
			p.X = at.X - size.X - dp(18)
		}
	}
	p.X, p.Y = max(window.Min.X+4, min(p.X, window.Max.X-size.X-4)), max(window.Min.Y+4, min(p.Y, window.Max.Y-size.Y-4))
	r := image.Rectangle{Min: p, Max: p.Add(size)}
	MarkRect("tooltip", r)
	paint.FillShape(c.Ops(), color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 255}, clip.UniformRRect(r, dp(3)).Op(c.Ops()))
	paint.FillShape(c.Ops(), color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 255}, clip.UniformRRect(r.Inset(1), dp(2)).Op(c.Ops()))
	c.Text(image.Rect(r.Min.X+dp(9), r.Min.Y+dp(4), r.Max.X-dp(8), r.Max.Y), text, 11, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, AlignStart)
}
