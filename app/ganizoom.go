package app

import (
	"image"
	"math"

	"gioui.org/f32"
	"gioui.org/op"

	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

var ganiZooms = []float64{0.25, 0.3, 0.35, 0.4, 0.5, 0.75, 1, 2, 3, 4, 8, 12, 16, 24, 32, 48, 64}

// zoomStep moves along the zoom list, keeping the canvas point under at (relative to the view center) in place.
func (gv *ganiView) zoomStep(steps int, at image.Point) {
	i := 0
	for i < len(ganiZooms)-1 && ganiZooms[i] < gv.zoom {
		i++
	}
	next := ganiZooms[clamp(i+steps, 0, len(ganiZooms)-1)]
	ratio := next / gv.zoom
	gv.panX, gv.panY = at.X-lgRound(float64(at.X-gv.panX)*ratio), at.Y-lgRound(float64(at.Y-gv.panY)*ratio)
	gv.zoom = next
}

// viewCenter is the screen position of the animation origin for the edited direction, which has its own quadrant in split view.
func (gv *ganiView) viewCenter(r image.Rectangle, an *gani.Animation) image.Point {
	at := image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2)
	if gv.split && !an.SingleDir {
		q := ganiEffectiveDir(an, gv.dir)
		at = image.Pt(r.Min.X+(q%2)*(r.Dx()/2)+r.Dx()/4, r.Min.Y+(q/2)*(r.Dy()/2)+r.Dy()/4)
	}
	return at.Add(image.Pt(gv.panX, gv.panY))
}

func ganiScaled(v int, z float64) int { return int(math.Round(float64(v) * z)) }

func ganiScaleRect(r image.Rectangle, center image.Point, z float64) image.Rectangle {
	if r.Empty() {
		return r
	}
	at := func(p image.Point) image.Point {
		return center.Add(image.Pt(ganiScaled(p.X-center.X, z), ganiScaled(p.Y-center.Y, z)))
	}
	return image.Rectangle{Min: at(r.Min), Max: at(r.Max)}
}

func pushGaniZoom(ops *op.Ops, origin image.Point, z float64) op.TransformStack {
	return op.Affine(f32.Affine2D{}.Scale(f32.Pt(float32(origin.X), float32(origin.Y)), f32.Pt(float32(z), float32(z)))).Push(ops)
}

func renderGaniZoomed(c *ui.Context, x, y int, an *gani.Animation, frame, dir int, z float64) {
	defer pushGaniZoom(c.Ops(), image.Pt(x, y), z).Pop()
	gani.RenderAt(c, x, y, an, frame, dir, 1, nil)
}
