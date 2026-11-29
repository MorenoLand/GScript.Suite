package app

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/png"

	"github.com/MorenoLand/GScript.Suite2/gani"
)

// exportGaniWebM renders the animation to PNG frames and hands them to the
// browser MediaRecorder layer. It is only used on js/wasm.
func (a *App) exportGaniWebM(an *gani.Animation, gv *ganiView, name string) bool {
	if an == nil || gv == nil || len(an.Frames) == 0 {
		return false
	}
	dir := gv.dir
	if dir < 0 || dir > 3 {
		dir = 2
	}
	const zoom = 2
	union := image.Rectangle{}
	bounds := make([]image.Rectangle, len(an.Frames))
	for i := range an.Frames {
		bb := gani.FrameBounds(an, i, dir)
		bounds[i] = bb
		if bb.Empty() {
			continue
		}
		if union.Empty() {
			union = bb
		} else {
			union = union.Union(bb)
		}
	}
	if union.Empty() {
		return false
	}
	w, h := union.Dx()*zoom, union.Dy()*zoom
	pngs := make([][]byte, 0, len(an.Frames))
	delays := make([]int, 0, len(an.Frames))
	for i, f := range an.Frames {
		canvas := image.NewRGBA(image.Rect(0, 0, w, h))
		img := gani.RenderImage(an, i, dir, zoom)
		bb := bounds[i]
		dst := image.Rect(
			(bb.Min.X-union.Min.X)*zoom,
			(bb.Min.Y-union.Min.Y)*zoom,
			(bb.Min.X-union.Min.X)*zoom+img.Bounds().Dx(),
			(bb.Min.Y-union.Min.Y)*zoom+img.Bounds().Dy(),
		)
		draw.Draw(canvas, dst, img, image.Point{}, draw.Over)
		var buf bytes.Buffer
		if err := png.Encode(&buf, canvas); err != nil {
			return false
		}
		pngs = append(pngs, buf.Bytes())
		d := f.Duration
		if d <= 0 {
			d = 50
		}
		delays = append(delays, d)
	}
	a.webmTarget = 2
	return webMExportJS(w, h, 20, pngs, delays, name+".webm")
}

var errWebMUnavailable = errors.New("WebM export is not available in this build")
