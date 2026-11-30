package app

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"path/filepath"
	"runtime"
	"strings"

	"gioui.org/gpu/headless"
	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type screenshotOptions struct {
	open                              bool
	npcs, chars, signs, links, chests bool
}

func (a *App) exportScreenshot() {
	if a.activeLevel() == nil {
		return
	}
	a.closeModals()
	a.shot = screenshotOptions{open: true, npcs: true, chars: true, chests: true}
}

func (a *App) screenshotImage(c *ui.Context, ed *level.Editor) (*image.RGBA, error) {
	full := image.Rect(0, 0, ed.Level.Width*16, ed.Level.Height*16)
	view := image.Rect(0, 0, min(full.Dx(), 4096), min(full.Dy(), 4096))
	w, err := headless.NewWindow(view.Dx(), view.Dy())
	if err != nil {
		return nil, err
	}
	defer w.Release()
	sub := *c
	sub.Gtx = c.Gtx.Disabled()
	o := a.shot
	opt := level.RenderOptions{ShowNPCs: o.npcs, HideCharacters: !o.chars, ShowSigns: o.signs, ShowLinks: o.links, HideChests: !o.chests, ShowPlaceholders: a.showPlaceholders, NickSize: a.nickFontSize, ChatSize: a.chatFontSize}
	img, part := image.NewRGBA(full), image.NewRGBA(view)
	for y := 0; y < full.Dy(); y += view.Dy() {
		for x := 0; x < full.Dx(); x += view.Dx() {
			sub.Gtx.Ops = new(op.Ops)
			ui.Fill(sub.Ops(), view, color.NRGBA{A: 255})
			ed.DrawTiles(sub.Ops(), view, image.Pt(-x, -y), 1, true)
			shift := op.Offset(image.Pt(-x, -y)).Push(sub.Ops())
			for _, object := range ed.Level.Objects {
				at := ed.Placed(object)
				level.DrawObject(&sub, image.Pt(int(at.X*16), int(at.Y*16)+ed.TerrainOffset(int(at.X), int(at.Y))), object, 1, opt)
			}
			shift.Pop()
			if err := w.Frame(sub.Ops()); err != nil {
				return nil, err
			}
			if err := w.Screenshot(part); err != nil {
				return nil, err
			}
			draw.Draw(img, view.Add(image.Pt(x, y)), part, image.Point{}, draw.Src)
		}
	}
	return img, nil
}

func (a *App) saveScreenshot(c *ui.Context) {
	ed := a.activeLevel()
	if ed == nil {
		return
	}
	var buf bytes.Buffer
	img, err := a.screenshotImage(c, ed)
	if err == nil {
		err = png.Encode(&buf, img)
	}
	if err != nil {
		a.status = "Screenshot failed: " + err.Error()
		return
	}
	name := "level"
	if ed.Name != "" {
		name = strings.TrimPrefix(filepath.Base(ed.Name), "*")
	}
	if runtime.GOOS == "js" {
		downloadFile(name+".png", buf.Bytes())
		return
	}
	a.saveBytesNative(strings.TrimSuffix(name, filepath.Ext(name))+".png", buf.Bytes())
}

func (a *App) drawScreenshotDialog(c *ui.Context, window image.Rectangle) {
	a.modalBlockOnly(c, window)
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	size := image.Pt(dp(240), dp(228))
	r := image.Rectangle{Max: size}.Add(window.Min.Add(window.Size().Sub(size).Div(2)))
	ui.MarkRect("screenshot.dialog", r)
	_, block := a.area("shot.box").Update(c.Gtx, r, pointer.CursorDefault)
	block()
	ink := color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}
	ui.Fill(c.Ops(), r, color.NRGBA{R: 0x2b, G: 0x2b, B: 0x2b, A: 255})
	ui.Stroke(c.Ops(), r, 2, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255})
	c.TextMid(image.Rect(r.Min.X+dp(24), r.Min.Y+dp(21), r.Max.X, r.Min.Y+dp(39)), "Screenshot Options", 12, ink, ui.AlignStart)
	y := r.Min.Y + dp(36)
	for _, row := range []struct {
		id, label string
		value     *bool
	}{{"shot.npcs", "Show NPCs / Baddies", &a.shot.npcs}, {"shot.chars", "Show Characters", &a.shot.chars}, {"shot.signs", "Show Signs", &a.shot.signs}, {"shot.links", "Show Links", &a.shot.links}, {"shot.chests", "Show Chests", &a.shot.chests}} {
		rr := image.Rect(r.Min.X+dp(24), y, r.Max.X-dp(24), y+dp(26))
		y = rr.Max.Y
		ui.MarkRect(row.id, rr)
		info, reg := a.area(row.id).Update(c.Gtx, rr, pointer.CursorPointer)
		reg()
		if info.Clicked {
			*row.value = !*row.value
		}
		box := image.Rect(rr.Min.X+dp(1), rr.Min.Y+dp(7), rr.Min.X+dp(14), rr.Min.Y+dp(20))
		if *row.value {
			ui.Fill(c.Ops(), box, color.NRGBA{G: 0x75, B: 0xff, A: 255})
			ui.CheckMark(c.Ops(), box, iconWhite)
		} else {
			ui.Fill(c.Ops(), box, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			ui.Stroke(c.Ops(), box, 1, color.NRGBA{R: 0x76, G: 0x76, B: 0x76, A: 255})
		}
		c.TextMid(image.Rect(box.Max.X+dp(7), rr.Min.Y, rr.Max.X, rr.Max.Y), row.label, 12, ink, ui.AlignStart)
	}
	button := func(id, label string, br image.Rectangle) bool {
		ui.MarkRect(id, br)
		info, reg := a.area(id).Update(c.Gtx, br, pointer.CursorPointer)
		reg()
		bg := color.NRGBA{R: 0xef, G: 0xef, B: 0xef, A: 255}
		if info.Hover {
			bg = color.NRGBA{R: 0xe5, G: 0xe5, B: 0xe5, A: 255}
		}
		ui.Bevel(c.Ops(), br, bg, color.NRGBA{R: 0x76, G: 0x76, B: 0x76, A: 255}, info.Pressed && info.Hover)
		c.TextMid(br, label, 12, color.NRGBA{A: 255}, ui.AlignCenter)
		return info.Clicked
	}
	by := r.Min.Y + dp(178)
	if button("shot.save", "Save", image.Rect(r.Max.X-dp(184), by, r.Max.X-dp(114), by+dp(28))) {
		a.shot.open = false
		a.saveScreenshot(c)
	}
	if button("shot.cancel", "Cancel", image.Rect(r.Max.X-dp(104), by, r.Max.X-dp(27), by+dp(28))) {
		a.shot.open = false
	}
}
