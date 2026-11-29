package gani

import (
	"fmt"
	"image"
	"image/color"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type effectKind int

const (
	effectNone effectKind = iota
	effectTint
	effectAdd
	effectErase
)

func (sp *Sprite) effect() (effectKind, [4]float64) {
	tint, mode := [4]float64{1, 1, 1, 1}, -1
	if sp.ColorEffect != nil {
		for i, v := range sp.ColorEffect {
			tint[i] = max(0, min(1, v))
		}
	}
	if sp.Mode != nil {
		mode = *sp.Mode
	}
	switch {
	case mode == 2:
		return effectErase, tint
	case sp.ColorEffect == nil || tint == [4]float64{1, 1, 1, 1} && mode <= 1:
		return effectNone, tint
	case mode == 0:
		return effectAdd, tint
	}
	return effectTint, tint
}

func effectSource(col color.NRGBA, kind effectKind, tint [4]float64) (r, g, b, a float64) {
	a = float64(col.A) / 255 * tint[3]
	if kind == effectErase {
		return 0, 0, 0, a
	}
	return float64(col.R) * tint[0] * a, float64(col.G) * tint[1] * a, float64(col.B) * tint[2] * a, a
}

func compositeEffect(img *image.RGBA, x, y int, col color.NRGBA, kind effectKind, tint [4]float64) {
	r, g, b, a := effectSource(col, kind, tint)
	d := img.RGBAAt(x, y)
	keep := 1 - a
	if kind == effectAdd {
		keep = 1
	}
	mix := func(src float64, dst uint8) uint8 { return uint8(min(255, src+float64(dst)*keep+0.5)) }
	alpha := mix(a*255, d.A)
	if kind == effectErase {
		alpha = uint8(float64(d.A)*keep + 0.5)
	}
	img.SetRGBA(x, y, color.RGBA{mix(r, d.R), mix(g, d.G), mix(b, d.B), alpha})
}

var effectCache = map[string]*image.RGBA{}

// effectImage is the premultiplied crop the canvas blends; additive pixels carry no coverage so they add to what is below.
func effectImage(img image.Image, src image.Rectangle, kind effectKind, tint [4]float64) *image.RGBA {
	key := fmt.Sprintf("%p:%v:%d:%v", img, src, kind, tint)
	if cached := effectCache[key]; cached != nil {
		return cached
	}
	out := image.NewRGBA(image.Rect(0, 0, src.Dx(), src.Dy()))
	for y := 0; y < src.Dy(); y++ {
		for x := 0; x < src.Dx(); x++ {
			at := image.Pt(src.Min.X+x, src.Min.Y+y)
			if !at.In(img.Bounds()) {
				continue
			}
			r, g, b, a := effectSource(color.NRGBAModel.Convert(img.At(at.X, at.Y)).(color.NRGBA), kind, tint)
			if kind == effectAdd {
				a = 0
			}
			out.SetRGBA(x, y, color.RGBA{uint8(r + 0.5), uint8(g + 0.5), uint8(b + 0.5), uint8(a*255 + 0.5)})
		}
	}
	if len(effectCache) > 256 {
		for _, old := range effectCache {
			ui.Forget(old)
		}
		clear(effectCache)
	}
	effectCache[key] = out
	assets.Retain(out)
	return out
}
