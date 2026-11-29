package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

type colorDialog struct {
	title     string
	h, s, v   float64
	apply     func(color.NRGBA)
	field     *image.RGBA
	fieldHue  float64
	hueStrip  *image.RGBA
	inputSeed int
}

func (a *App) openColorDialog(title string, current color.NRGBA, apply func(color.NRGBA)) {
	a.colorSeed++
	d := &colorDialog{title: title, apply: apply, inputSeed: a.colorSeed}
	d.h, d.s, d.v = rgbToHSV(current)
	a.colorDlg = d
}

func rgbToHSV(col color.NRGBA) (float64, float64, float64) {
	r, g, b := float64(col.R)/255, float64(col.G)/255, float64(col.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	d, h, s := hi-lo, 0.0, 0.0
	if d > 0 {
		switch hi {
		case r:
			h = math.Mod((g-b)/d+6, 6)
		case g:
			h = (b-r)/d + 2
		default:
			h = (r-g)/d + 4
		}
	}
	if hi > 0 {
		s = d / hi
	}
	return h / 6, s, hi
}

func hsvToRGB(h, s, v float64) color.NRGBA {
	channel := func(n float64) uint8 {
		k := math.Mod(n+h*6, 6)
		return uint8(math.Round(255 * (v - v*s*max(0, min(k, 4-k, 1)))))
	}
	return color.NRGBA{R: channel(5), G: channel(3), B: channel(1), A: 255}
}

func (a *App) drawColorDialog(c *ui.Context, window image.Rectangle) {
	d := a.colorDlg
	a.modalBackdrop(c, window)
	r := centered(window, 252, 300)
	ui.MarkRect("color.dialog", r)
	ui.Fill(c.Ops(), r, c.Th.Panel)
	ui.Stroke(c.Ops(), r, 1, c.Th.Border)
	c.TextMid(image.Rect(r.Min.X+12, r.Min.Y+4, r.Max.X-12, r.Min.Y+30), d.title, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	field := image.Rect(r.Min.X+12, r.Min.Y+34, r.Min.X+240, r.Min.Y+184)
	strip := image.Rect(field.Min.X, field.Max.Y+8, field.Max.X, field.Max.Y+24)
	fraction := func(v, size int) float64 { return max(0, min(1, float64(v)/float64(size-1))) }
	info, reg := a.area("colorField").Update(c.Gtx, field, pointer.CursorCrosshair)
	reg()
	if info.Started || info.Pressed {
		d.s, d.v = fraction(info.Position.X, field.Dx()), 1-fraction(info.Position.Y, field.Dy())
		d.inputSeed = a.nextColorSeed()
	}
	hue, hueReg := a.area("colorHue").Update(c.Gtx, strip, pointer.CursorPointer)
	hueReg()
	if hue.Started || hue.Pressed {
		d.h = fraction(hue.Position.X, strip.Dx())
		d.inputSeed = a.nextColorSeed()
	}
	if d.field == nil || d.fieldHue != d.h {
		d.field, d.fieldHue = image.NewRGBA(image.Rect(0, 0, field.Dx(), field.Dy())), d.h
		for y := 0; y < field.Dy(); y++ {
			for x := 0; x < field.Dx(); x++ {
				d.field.Set(x, y, hsvToRGB(d.h, fraction(x, field.Dx()), 1-fraction(y, field.Dy())))
			}
		}
	}
	if d.hueStrip == nil {
		d.hueStrip = image.NewRGBA(image.Rect(0, 0, strip.Dx(), strip.Dy()))
		for y := 0; y < strip.Dy(); y++ {
			for x := 0; x < strip.Dx(); x++ {
				d.hueStrip.Set(x, y, hsvToRGB(fraction(x, strip.Dx()), 1, 1))
			}
		}
	}
	ui.DrawImage(c.Ops(), d.field, field, false)
	ui.DrawImage(c.Ops(), d.hueStrip, strip, false)
	at := image.Pt(field.Min.X+int(d.s*float64(field.Dx()-1)), field.Min.Y+int((1-d.v)*float64(field.Dy()-1)))
	ui.WithClip(c.Ops(), field, func() { ui.Stroke(c.Ops(), image.Rect(at.X-4, at.Y-4, at.X+5, at.Y+5), 2, iconWhite) })
	hx := strip.Min.X + int(d.h*float64(strip.Dx()-1))
	ui.Stroke(c.Ops(), image.Rect(hx-3, strip.Min.Y-2, hx+4, strip.Max.Y+2), 2, iconWhite)
	col := hsvToRGB(d.h, d.s, d.v)
	a.drawColorWell(c, image.Rect(r.Min.X+12, strip.Max.Y+10, r.Min.X+72, strip.Max.Y+36), col)
	hex := fmt.Sprintf("#%02x%02x%02x", col.R, col.G, col.B)
	id := fmt.Sprintf("colorHex:%d", d.inputSeed)
	if v, _ := c.Input(a.input(id), image.Rect(r.Min.X+80, strip.Max.Y+10, r.Max.X-12, strip.Max.Y+36), hex, ""); v != hex {
		if typed, ok := parseHexColor(strings.TrimSpace(v)); ok && len(strings.TrimSpace(v)) == 7 {
			d.h, d.s, d.v = rgbToHSV(typed)
		}
	}
	if c.Button(a.bs("colorOK"), image.Rect(r.Max.X-168, r.Max.Y-38, r.Max.X-92, r.Max.Y-10), "OK", ui.ButtonOptions{Kind: ui.ButtonToolbar}) {
		d.apply(hsvToRGB(d.h, d.s, d.v))
		a.colorDlg = nil
	}
	if c.Button(a.bs("colorCancel"), image.Rect(r.Max.X-88, r.Max.Y-38, r.Max.X-12, r.Max.Y-10), "Cancel", ui.ButtonOptions{Kind: ui.ButtonToolbar}) {
		a.colorDlg = nil
	}
}

func (a *App) nextColorSeed() int {
	a.colorSeed++
	return a.colorSeed
}
