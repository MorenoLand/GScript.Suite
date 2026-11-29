package app

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

type tabSnapshot struct {
	doc  *Doc
	size image.Point
	img  paint.ImageOp
}

func (a *App) captureTabPreview(c *ui.Context, size image.Point, drawDoc func(*ui.Context)) {
	idx := a.tabBar.DragFrom
	if idx < 0 || idx >= len(a.docs) || a.tabSnap.doc == a.docs[idx] {
		return
	}
	a.tabSnap = tabSnapshot{doc: a.docs[idx]}
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		return
	}
	defer w.Release()
	sub := *c
	sub.Gtx = c.Gtx.Disabled()
	sub.Gtx.Ops = new(op.Ops)
	bar, active := a.tabBar, a.active
	a.active, a.tabsBottom = idx, 0
	ui.Fill(sub.Gtx.Ops, image.Rectangle{Max: size}, a.theme.WindowBg)
	drawDoc(&sub)
	a.tabBar, a.active = bar, active
	shot := image.NewRGBA(image.Rectangle{Max: size})
	if w.Frame(sub.Gtx.Ops) != nil || w.Screenshot(shot) != nil || a.tabsBottom <= 0 || a.tabsBottom >= size.Y {
		return
	}
	body := image.NewRGBA(image.Rect(0, 0, size.X, size.Y-a.tabsBottom))
	draw.Draw(body, body.Bounds(), shot, image.Pt(0, a.tabsBottom), draw.Src)
	a.tabSnap.size, a.tabSnap.img = body.Bounds().Size(), paint.NewImageOp(body)
}

// drawTabDragPreview paints the floating tab and scaled document snapshot that follow the pointer during a tab drag.
func (a *App) drawTabDragPreview(c *ui.Context) {
	idx := a.tabBar.DragFrom
	if !a.tabBar.DragActive || idx < 0 || idx >= len(a.docs) || a.tabSnap.doc != a.docs[idx] {
		return
	}
	d := a.docs[idx]
	px := func(v float32) int { return c.Gtx.Dp(unit.Dp(v)) }
	head := px(28)
	hw := c.Fonts.Measure(c.Gtx, d.Title, c.Metrics.BodySize, c.Metrics.FontName, 1<<20, ui.AlignStart).X + px(58)
	view := image.Point{}
	scale := float32(0)
	if s := a.tabSnap.size; s.X > 0 && s.Y > 0 {
		scale = float32(math.Min(math.Min(float64(px(360))/float64(s.X), float64(px(220))/float64(s.Y)), 1))
		view = image.Pt(max(1, int(math.Round(float64(float32(s.X)*scale)))), max(1, int(math.Round(float64(float32(s.Y)*scale)))))
	}
	width := max(view.X, min(max(hw, px(180)), px(360))) + 2
	origin := image.Pt(a.tabBar.DragX+14, a.tabBar.DragY+16)
	defer op.Affine(f32.Affine2D{}.Scale(f32.Pt(0, 0), f32.Pt(1.02, 1.02)).Offset(f32.Pt(float32(origin.X), float32(origin.Y)))).Push(c.Ops()).Pop()
	box := image.Rect(0, 0, width, head+view.Y+2)
	for i := px(11); i > 0; i -= 2 {
		paint.FillShape(c.Ops(), color.NRGBA{A: 18}, clip.UniformRRect(box.Add(image.Pt(0, px(10))).Inset(-i+px(5)), px(4)+i).Op(c.Ops()))
	}
	defer clip.UniformRRect(box, px(4)).Push(c.Ops()).Pop()
	ui.Fill(c.Ops(), box, color.NRGBA{R: 0x2b, G: 0x2b, B: 0x2b, A: 0xfa})
	tx := px(17)
	if icon := docIcon(d); icon != nil {
		ui.DrawImage(c.Ops(), icon, image.Rect(tx, (head-px(18))/2, tx+px(18), (head+px(18))/2), true)
		tx += px(24)
	}
	c.TextMid(image.Rect(tx, 1, width-px(8), head), d.Title, c.Metrics.BodySize, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, ui.AlignStart)
	ui.Fill(c.Ops(), image.Rect(0, head, width, head+1), color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff})
	if view.Y > 0 {
		area := image.Rect(1, head+1, width-1, head+1+view.Y)
		ui.Fill(c.Ops(), area, color.NRGBA{R: 0x1f, G: 0x21, B: 0x26, A: 0xff})
		stack := clip.Rect(area).Push(c.Ops())
		tr := op.Affine(f32.Affine2D{}.Scale(f32.Pt(0, 0), f32.Pt(scale, scale)).Offset(f32.Pt(1, float32(head+1)))).Push(c.Ops())
		bounds := clip.Rect{Max: a.tabSnap.size}.Push(c.Ops())
		a.tabSnap.img.Add(c.Ops())
		paint.PaintOp{}.Add(c.Ops())
		bounds.Pop()
		tr.Pop()
		stack.Pop()
	}
	light, dark := color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff}, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff}
	ui.Fill(c.Ops(), image.Rect(0, box.Max.Y-1, width, box.Max.Y), dark)
	ui.Fill(c.Ops(), image.Rect(width-1, 0, width, box.Max.Y), dark)
	ui.Fill(c.Ops(), image.Rect(0, 0, width, 1), light)
	ui.Fill(c.Ops(), image.Rect(0, 0, 1, box.Max.Y), light)
}
