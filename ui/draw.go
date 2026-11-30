package ui

import (
	"image"
	"image/color"
	"image/draw"
	"maps"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	xdraw "golang.org/x/image/draw"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/theme"
)

// Fill paints a rectangle.
func Fill(ops *op.Ops, r image.Rectangle, col color.NRGBA) {
	if r.Empty() || col.A == 0 {
		return
	}
	defer clip.Rect(r).Push(ops).Pop()
	paint.Fill(ops, theme.Map(col))
}

// FillF paints a rectangle with float bounds.
func FillF(ops *op.Ops, x, y, w, h float32, col color.NRGBA) {
	Fill(ops, image.Rect(int(x), int(y), int(x+w+0.5), int(y+h+0.5)), col)
}

// Stroke paints a rectangular border inside r.
func Stroke(ops *op.Ops, r image.Rectangle, width int, col color.NRGBA) {
	if r.Empty() || width <= 0 || col.A == 0 {
		return
	}
	if width*2 >= r.Dx() || width*2 >= r.Dy() {
		Fill(ops, r, col)
		return
	}
	Fill(ops, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+width), col)
	Fill(ops, image.Rect(r.Min.X, r.Max.Y-width, r.Max.X, r.Max.Y), col)
	Fill(ops, image.Rect(r.Min.X, r.Min.Y, r.Min.X+width, r.Max.Y), col)
	Fill(ops, image.Rect(r.Max.X-width, r.Min.Y, r.Max.X, r.Max.Y), col)
}

// Raised paints the classic GSuite raised control: fill, light top/left border
// and dark bottom/right border.
func Raised(ops *op.Ops, r image.Rectangle, fill, light, dark color.NRGBA) {
	Fill(ops, r, fill)
	Fill(ops, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), light)
	Fill(ops, image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), light)
	Fill(ops, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), dark)
	Fill(ops, image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), dark)
}

// Sunken paints an inset control.
func Sunken(ops *op.Ops, r image.Rectangle, fill, light, dark color.NRGBA) {
	Fill(ops, r, fill)
	Fill(ops, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), dark)
	Fill(ops, image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), dark)
	Fill(ops, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), light)
	Fill(ops, image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), light)
}

// Bevel paints a button body lit from its fill and shaded from its edge color, raised until pressed.
func Bevel(ops *op.Ops, r image.Rectangle, fill, edge color.NRGBA, pressed bool) {
	fill = theme.Map(fill)
	paintEdge, light, dark := Raised, theme.Mix(fill, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, 0.2), theme.Mix(theme.Map(edge), color.NRGBA{A: 255}, 0.55)
	if pressed {
		paintEdge = Sunken
	}
	paintEdge(ops, r, fill, light, dark)
}

// DrawImage paints img into r.
func DrawImage(ops *op.Ops, img image.Image, r image.Rectangle, nearest bool) {
	if img == nil || r.Empty() {
		return
	}
	if b := img.Bounds(); nearest && shrinks(b, r) && assets.Retained(img) {
		drawShrunk(ops, img, b, r)
		return
	}
	defer clip.Rect(r).Push(ops).Pop()
	paintImage(ops, img, r, nearest)
}

// DrawSubImage paints a source rectangle of img into dst.
func DrawSubImage(ops *op.Ops, img image.Image, src, dst image.Rectangle, nearest bool) {
	if img == nil || dst.Empty() || src.Empty() {
		return
	}
	sub, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok {
		DrawImage(ops, img, dst, nearest)
		return
	}
	retained := assets.Retained(img)
	if retained && nearest && src.In(img.Bounds()) {
		if shrinks(src, dst) {
			drawShrunk(ops, img, src, dst)
			return
		}
		DrawImageOp(ops, imageOp(img), src.Sub(img.Bounds().Min), dst, true)
		return
	}
	key := cropKey{img, src}
	cached, found := cropOps[key]
	if !retained || !found {
		cropped := image.NewRGBA(image.Rect(0, 0, src.Dx(), src.Dy()))
		draw.Draw(cropped, cropped.Bounds(), sub.SubImage(src), src.Min, draw.Src)
		if !retained {
			paintImage(ops, cropped, dst, nearest)
			return
		}
		if len(cropOps) >= 8192 {
			clear(cropOps)
		}
		cached = paint.NewImageOp(cropped)
		cropOps[key] = cached
	}
	DrawImageOp(ops, cached, image.Rectangle{Max: cached.Size()}, dst, nearest)
}

type cropKey struct {
	img image.Image
	src image.Rectangle
}

type shrinkKey struct {
	img  image.Image
	src  image.Rectangle
	size image.Point
}

var (
	imageOps  = map[image.Image]paint.ImageOp{}
	cropOps   = map[cropKey]paint.ImageOp{}
	shrinkOps = map[shrinkKey]paint.ImageOp{}
)

func shrinks(src, dst image.Rectangle) bool { return dst.Dx() < src.Dx() && dst.Dy() < src.Dy() }

// drawShrunk paints a cached copy of src resized to dst, because a scaled draw costs a GPU path every frame.
func drawShrunk(ops *op.Ops, img image.Image, src, dst image.Rectangle) {
	key := shrinkKey{img, src, dst.Size()}
	cached, ok := shrinkOps[key]
	if !ok {
		small := image.NewRGBA(image.Rectangle{Max: key.size})
		xdraw.NearestNeighbor.Scale(small, small.Rect, img, src, xdraw.Src, nil)
		if len(shrinkOps) >= 16384 {
			clear(shrinkOps)
		}
		cached = paint.NewImageOp(small)
		shrinkOps[key] = cached
	}
	DrawImageOp(ops, cached, image.Rectangle{Max: key.size}, dst, true)
}

// Forget releases a replaced image and its cached uploads.
func Forget(img image.Image) {
	assets.Release(img)
	delete(imageOps, img)
	for key := range cropOps {
		if key.img == img {
			delete(cropOps, key)
		}
	}
	maps.DeleteFunc(shrinkOps, func(key shrinkKey, _ paint.ImageOp) bool { return key.img == img })
}

func imageOp(img image.Image) paint.ImageOp {
	if !assets.Retained(img) {
		return paint.NewImageOp(img)
	}
	cached, ok := imageOps[img]
	if !ok {
		cached = paint.NewImageOp(img)
		imageOps[img] = cached
	}
	return cached
}

// DrawImageOp maps the src rectangle of an uploaded image onto dst.
func DrawImageOp(ops *op.Ops, imgOp paint.ImageOp, src, dst image.Rectangle, nearest bool) {
	if src.Empty() || dst.Empty() {
		return
	}
	defer clip.Rect(dst).Push(ops).Pop()
	sx := float32(dst.Dx()) / float32(src.Dx())
	sy := float32(dst.Dy()) / float32(src.Dy())
	defer op.Offset(dst.Min).Push(ops).Pop()
	defer op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(sx, sy))).Push(ops).Pop()
	defer op.Offset(image.Pt(-src.Min.X, -src.Min.Y)).Push(ops).Pop()
	if nearest {
		imgOp.Filter = paint.FilterNearest
	}
	imgOp.Add(ops)
	paint.PaintOp{}.Add(ops)
}

func paintImage(ops *op.Ops, img image.Image, dst image.Rectangle, nearest bool) {
	if b := img.Bounds(); !b.Empty() {
		DrawImageOp(ops, imageOp(img), image.Rectangle{Max: b.Size()}, dst, nearest)
	}
}

// DrawIcon paints a tinted SVG icon centred in r.
func DrawIcon(ops *op.Ops, img image.Image, r image.Rectangle) {
	drawIcon(ops, img, r, true)
}

// DrawIconSmooth draws a scaled icon with interpolation, matching browser
// scaling of the 32px utility bitmaps.
func DrawIconSmooth(ops *op.Ops, img image.Image, r image.Rectangle) {
	drawIcon(ops, img, r, false)
}

func drawIcon(ops *op.Ops, img image.Image, r image.Rectangle, nearest bool) {
	if img == nil {
		return
	}
	sz := r.Dx()
	if r.Dy() < sz {
		sz = r.Dy()
	}
	x := r.Min.X + (r.Dx()-sz)/2
	y := r.Min.Y + (r.Dy()-sz)/2
	DrawImage(ops, img, image.Rect(x, y, x+sz, y+sz), nearest)
}

// Checkerboard paints the transparent-image checker pattern.
func Checkerboard(ops *op.Ops, r image.Rectangle, a, b color.NRGBA, cell int) {
	if cell < 2 {
		cell = 8
	}
	Fill(ops, r, a)
	for y := r.Min.Y; y < r.Max.Y; y += cell {
		for x := r.Min.X; x < r.Max.X; x += cell {
			if ((x-r.Min.X)/cell+(y-r.Min.Y)/cell)%2 == 0 {
				continue
			}
			Fill(ops, image.Rect(x, y, min(x+cell, r.Max.X), min(y+cell, r.Max.Y)), b)
		}
	}
}

// Grid paints 1px grid lines every step pixels.
func Grid(ops *op.Ops, r image.Rectangle, step int, col color.NRGBA) {
	if step < 1 || r.Empty() {
		return
	}
	for x := r.Min.X; x < r.Max.X; x += step {
		Fill(ops, image.Rect(x, r.Min.Y, x+1, r.Max.Y), col)
	}
	for y := r.Min.Y; y < r.Max.Y; y += step {
		Fill(ops, image.Rect(r.Min.X, y, r.Max.X, y+1), col)
	}
	Fill(ops, image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), col)
	Fill(ops, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), col)
}

// WithClip runs fn with a rectangular clip.
func WithClip(ops *op.Ops, r image.Rectangle, fn func()) {
	if r.Empty() {
		return
	}
	defer clip.Rect(r).Push(ops).Pop()
	fn()
}

// WithOffset runs fn with a translation.
func WithOffset(ops *op.Ops, x, y int, fn func()) {
	defer op.Offset(image.Pt(x, y)).Push(ops).Pop()
	fn()
}

// WithScale runs fn with a uniform scale around the origin.
func WithScale(ops *op.Ops, scale float32, fn func()) {
	defer op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(scale, scale))).Push(ops).Pop()
	fn()
}

// WithOpacity runs fn with the paint opacity multiplied by alpha (0..1).
func WithOpacity(ops *op.Ops, alpha float32, fn func()) {
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}
	defer paint.PushOpacity(ops, alpha).Pop()
	fn()
}

// Dp converts dp to pixels.
func Dp(gtx layout.Context, v unit.Dp) int { return gtx.Metric.Dp(v) }

// Sp converts sp to pixels.
func Sp(gtx layout.Context, v unit.Sp) int { return gtx.Metric.Sp(v) }
