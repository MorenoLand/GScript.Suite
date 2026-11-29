package app

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func (a *App) drawGaniGuides(c *ui.Context, origin image.Point, area image.Rectangle, gv *ganiView) {
	z := gv.zoom
	rect := func(x0, y0, x1, y1 float64, col color.NRGBA) {
		ui.Fill(c.Ops(), image.Rect(origin.X+lgRound(x0*z), origin.Y+lgRound(y0*z), origin.X+lgRound(x1*z), origin.Y+lgRound(y1*z)), col)
	}
	if a.ganiGuides {
		bg := c.Th.CanvasVoid
		light := func(v uint8) uint8 { return uint8(float64(v) + 0.4*float64(255-v)) }
		col := color.NRGBA{R: light(bg.R), G: light(bg.G), B: light(bg.B), A: 153}
		for y := math.Floor(float64(area.Min.Y-origin.Y)/(4*z)) * 4; y*z < float64(area.Max.Y-origin.Y); y += 4 {
			rect(0, y, 1, y+2, col)
		}
		for x := math.Floor(float64(area.Min.X-origin.X)/(4*z)) * 4; x*z < float64(area.Max.X-origin.X); x += 4 {
			rect(x, 0, x+2, 1, col)
		}
		for v := 1.5; v < 48.5; v += 4 {
			rect(48, v, 49, math.Min(v+2, 48.5), col)
			rect(v, 48, math.Min(v+2, 48.5), 49, col)
		}
	}
	if gv.pixelGrid {
		width := max(1, int(z/2))
		col := color.NRGBA{R: 255, G: 255, B: 255, A: uint8(31 * math.Min(1, z/2))}
		lo, hi := lgRound(-512*z), lgRound(512*z)
		for v := -512; v <= 512; v += 16 {
			at := lgRound(float64(v)*z) - width/2
			ui.Fill(c.Ops(), image.Rect(at, lo, at+width, hi).Add(origin), col)
			ui.Fill(c.Ops(), image.Rect(lo, at, hi, at+width).Add(origin), col)
		}
	}
}

func drawGaniDragIndicator(c *ui.Context, origin image.Point, an *gani.Animation, gv *ganiView) {
	if !gv.pieceDrag || gv.frame < 0 || gv.frame >= len(an.Frames) {
		return
	}
	pieces := an.Frames[gv.frame].Dirs[ganiEffectiveDir(an, gv.dir)]
	z := gv.zoom
	line, ring := color.NRGBA{R: 255, G: 200, A: 178}, color.NRGBA{R: 255, G: 200, A: 255}
	for i, start := range gv.pieceStartPos {
		if i < 0 || i >= len(pieces) {
			continue
		}
		w, h := ganiPieceSize(an, &pieces[i], z)
		sp := an.ResolvePiece(pieces[i])
		if sp == nil || w == 0 || h == 0 {
			continue
		}
		zoom, _, _ := ganiSpriteScale(sp)
		half := f32.Pt(float32(float64(sp.Width)*zoom*z/2), float32(float64(sp.Height)*zoom*z/2))
		from := f32.Pt(float32(origin.X+ganiScaled(start.X, z)), float32(origin.Y+ganiScaled(start.Y, z))).Add(half)
		to := f32.Pt(float32(origin.X+ganiScaled(pieces[i].XOffset, z)), float32(origin.Y+ganiScaled(pieces[i].YOffset, z))).Add(half)
		delta := to.Sub(from)
		if length := float32(math.Hypot(float64(delta.X), float64(delta.Y))); length > 0 {
			var dashes clip.Path
			dashes.Begin(c.Ops())
			for d := float32(0); d < length; d += 12 {
				dashes.MoveTo(from.Add(delta.Mul(d / length)))
				dashes.LineTo(from.Add(delta.Mul(min(d+6, length) / length)))
			}
			paint.FillShape(c.Ops(), line, clip.Stroke{Path: dashes.End(), Width: 2.5}.Op())
		}
		center := image.Pt(lgRound(float64(from.X)), lgRound(float64(from.Y)))
		dot := clip.Ellipse{Min: center.Sub(image.Pt(9, 9)), Max: center.Add(image.Pt(9, 9))}
		paint.FillShape(c.Ops(), color.NRGBA{R: 255, G: 200, A: 89}, dot.Op(c.Ops()))
		paint.FillShape(c.Ops(), ring, clip.Stroke{Path: dot.Path(c.Ops()), Width: 2.5}.Op())
	}
}
