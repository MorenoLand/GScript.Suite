package gani

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"math"

	"github.com/MorenoLand/GScript.Suite2/fsutil"
)

// RenderImage composites one frame direction into an RGBA image.
func RenderImage(a *Animation, frame, dir, zoom int) *image.RGBA {
	img, _ := RenderFrame(a, frame, dir, zoom)
	return img
}

// RenderFrame is RenderImage that also returns the animation-space box the image covers, omitting pieces whose sprite type is in skip.
func RenderFrame(a *Animation, frame, dir, zoom int, skip ...map[string]bool) (*image.RGBA, image.Rectangle) {
	if a == nil || len(a.Frames) == 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1)), image.Rectangle{}
	}
	if frame < 0 || frame >= len(a.Frames) {
		frame = 0
	}
	if dir < 0 || dir > 3 {
		dir = 2
	}
	if zoom < 1 {
		zoom = 1
	}
	type placed struct {
		piece Piece
		sp    *Sprite
		img   image.Image
	}
	var items []placed
	bb := image.Rectangle{}
	addItem := func(it placed) {
		items = append(items, it)
		sp := it.sp
		p := it.piece
		sz, sx, sy := spriteScale(sp)
		if sp.Rotation == 0 && sx == 1 && sy == 1 && sz == 1 {
			pr := image.Rect(p.XOffset, p.YOffset, p.XOffset+sp.Width, p.YOffset+sp.Height)
			if bb.Empty() {
				bb = pr
			} else {
				bb = bb.Union(pr)
			}
			return
		}
		cx := float64(p.XOffset) + float64(sp.Width)*sz/2
		cy := float64(p.YOffset) + float64(sp.Height)*sz/2
		hw := float64(sp.Width) * sz * sx / 2
		hh := float64(sp.Height) * sz * sy / 2
		ang := sp.Rotation * math.Pi / 180
		cos, sin := math.Cos(ang), math.Sin(ang)
		minX, minY := math.Inf(1), math.Inf(1)
		maxX, maxY := math.Inf(-1), math.Inf(-1)
		for _, q := range [][2]float64{{-hw, -hh}, {hw, -hh}, {hw, hh}, {-hw, hh}} {
			x := cx + q[0]*cos - q[1]*sin
			y := cy + q[0]*sin + q[1]*cos
			minX, minY = math.Min(minX, x), math.Min(minY, y)
			maxX, maxY = math.Max(maxX, x), math.Max(maxY, y)
		}
		pr := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY)))
		if bb.Empty() {
			bb = pr
		} else {
			bb = bb.Union(pr)
		}
	}
	var addPiece func(parent *Sprite, drawn placed, p Piece, parentAngle float64)
	addPiece = func(parent *Sprite, drawn placed, p Piece, parentAngle float64) {
		pz, px, py := spriteScale(parent)
		pcx := float64(p.XOffset) + float64(parent.Width)*pz/2
		pcy := float64(p.YOffset) + float64(parent.Height)*pz/2
		cos, sin := math.Cos(parentAngle), math.Sin(parentAngle)
		behind := max(0, min(parent.AttachBehind, len(parent.Attached)))
		for i, at := range parent.Attached {
			if i == behind {
				addItem(drawn)
			}
			child := a.Sprites[at.Index]
			if child == nil {
				continue
			}
			img := a.ImageFor(child)
			if img == nil {
				continue
			}
			cz, _, _ := spriteScale(child)
			relX := float64(at.Offset.X)*px + float64(child.Width)*cz/2 - float64(parent.Width)*pz/2
			relY := float64(at.Offset.Y)*py + float64(child.Height)*cz/2 - float64(parent.Height)*pz/2
			ccx := pcx + relX*cos - relY*sin
			ccy := pcy + relX*sin + relY*cos
			cp := Piece{
				SpriteIndex: child.Index,
				XOffset:     int(math.Round(ccx - float64(child.Width)*cz/2)),
				YOffset:     int(math.Round(ccy - float64(child.Height)*cz/2)),
			}
			csp := *child
			angle := parentAngle*180/math.Pi + child.Rotation
			csp.Rotation = angle
			addPiece(child, placed{cp, &csp, img}, cp, angle*math.Pi/180)
		}
		if behind == len(parent.Attached) {
			addItem(drawn)
		}
	}
	for _, p := range a.Frames[frame].Dirs[dir] {
		sp := a.ResolvePiece(p)
		if sp == nil || len(skip) > 0 && skip[0][sp.Type] {
			continue
		}
		img := a.ImageFor(sp)
		if img == nil {
			continue
		}
		addPiece(sp, placed{p, sp, img}, p, sp.Rotation*math.Pi/180)
	}
	if bb.Empty() {
		return image.NewRGBA(image.Rect(0, 0, 1, 1)), bb
	}
	img := image.NewRGBA(image.Rect(0, 0, bb.Dx()*zoom, bb.Dy()*zoom))
	for _, it := range items {
		p, sp, srcImg := it.piece, it.sp, it.img
		src := image.Rect(sp.Left, sp.Top, sp.Left+sp.Width, sp.Height+sp.Top)
		sz, sx, sy := spriteScale(sp)
		kind, tint := sp.effect()
		if sp.Rotation == 0 && sx == 1 && sy == 1 && sz == 1 {
			dst := image.Rect((p.XOffset-bb.Min.X)*zoom, (p.YOffset-bb.Min.Y)*zoom,
				(p.XOffset-bb.Min.X+sp.Width)*zoom, (p.YOffset-bb.Min.Y+sp.Height)*zoom)
			if kind != effectNone {
				for y := max(dst.Min.Y, 0); y < min(dst.Max.Y, img.Rect.Max.Y); y++ {
					for x := max(dst.Min.X, 0); x < min(dst.Max.X, img.Rect.Max.X); x++ {
						if at := image.Pt(src.Min.X+(x-dst.Min.X)/zoom, src.Min.Y+(y-dst.Min.Y)/zoom); at.In(srcImg.Bounds()) {
							compositeEffect(img, x, y, color.NRGBAModel.Convert(srcImg.At(at.X, at.Y)).(color.NRGBA), kind, tint)
						}
					}
				}
			} else if zoom == 1 {
				draw.Draw(img, dst, srcImg, src.Min, draw.Over)
			} else {
				scaled := image.NewRGBA(image.Rect(0, 0, dst.Dx(), dst.Dy()))
				for y := 0; y < dst.Dy(); y++ {
					for x := 0; x < dst.Dx(); x++ {
						scaled.Set(x, y, srcImg.At(src.Min.X+x/zoom, src.Min.Y+y/zoom))
					}
				}
				draw.Draw(img, dst, scaled, image.Point{}, draw.Over)
			}
			continue
		}
		cx := (float64(p.XOffset) + float64(sp.Width)/2 - float64(bb.Min.X)) * float64(zoom)
		cy := (float64(p.YOffset) + float64(sp.Height)/2 - float64(bb.Min.Y)) * float64(zoom)
		hw := float64(sp.Width) * sz * sx * float64(zoom) / 2
		hh := float64(sp.Height) * sz * sy * float64(zoom) / 2
		ang := sp.Rotation * math.Pi / 180
		cos, sin := math.Cos(ang), math.Sin(ang)
		minX, minY := math.Inf(1), math.Inf(1)
		maxX, maxY := math.Inf(-1), math.Inf(-1)
		for _, q := range [][2]float64{{-hw, -hh}, {hw, -hh}, {hw, hh}, {-hw, hh}} {
			x := cx + q[0]*cos - q[1]*sin
			y := cy + q[0]*sin + q[1]*cos
			minX, minY = math.Min(minX, x), math.Min(minY, y)
			maxX, maxY = math.Max(maxX, x), math.Max(maxY, y)
		}
		area := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY))).Intersect(img.Bounds())
		for y := area.Min.Y; y < area.Max.Y; y++ {
			for x := area.Min.X; x < area.Max.X; x++ {
				dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
				lx := (dx*cos + dy*sin) / (sz * sx * float64(zoom))
				ly := (-dx*sin + dy*cos) / (sz * sy * float64(zoom))
				px := sp.Width/2 + int(math.Floor(lx+0.5))
				py := sp.Height/2 + int(math.Floor(ly+0.5))
				if px < 0 || py < 0 || px >= sp.Width || py >= sp.Height {
					continue
				}
				col := color.NRGBAModel.Convert(srcImg.At(sp.Left+px, sp.Top+py)).(color.NRGBA)
				if col.A == 0 {
					continue
				}
				if kind != effectNone {
					compositeEffect(img, x, y, col, kind, tint)
					continue
				}
				if col.A == 255 {
					img.SetRGBA(x, y, color.RGBA{col.R, col.G, col.B, 255})
					continue
				}
				d := img.RGBAAt(x, y)
				a := uint32(col.A)
				ia := 255 - a
				img.SetRGBA(x, y, color.RGBA{
					R: uint8((uint32(col.R)*a + uint32(d.R)*ia) / 255),
					G: uint8((uint32(col.G)*a + uint32(d.G)*ia) / 255),
					B: uint8((uint32(col.B)*a + uint32(d.B)*ia) / 255),
					A: uint8((a*255 + uint32(d.A)*ia) / 255),
				})
			}
		}
	}
	return img, bb
}

func spriteScale(sp *Sprite) (zoom, sx, sy float64) {
	zoom, sx, sy = 1, 1, 1
	if sp.Zoom > 0 {
		zoom = sp.Zoom
	}
	if sp.XScale != 0 {
		sx = sp.XScale
	}
	if sp.YScale != 0 {
		sy = sp.YScale
	}
	return
}

// ExportGIF writes the animation as an animated GIF, one frame per ANI frame.
func ExportGIF(a *Animation, path string, zoom int) error {
	data, err := EncodeGIF(a, zoom)
	if err != nil {
		return err
	}
	return fsutil.WriteFile(path, data)
}

// EncodeGIF returns an animated GIF for the animation.
func EncodeGIF(a *Animation, zoom int) ([]byte, error) {
	if a == nil || len(a.Frames) == 0 {
		return nil, nil
	}
	var frames []*image.Paletted
	var delays []int
	palette := color.Palette{}
	for i := 0; i < 256; i++ {
		palette = append(palette, color.RGBA{R: uint8(i), G: uint8((i * 7) % 256), B: uint8((i * 13) % 256), A: 255})
	}
	bounds := image.Rectangle{}
	for i := range a.Frames {
		img := RenderImage(a, i, 2, zoom)
		if bounds.Empty() {
			bounds = img.Bounds()
		} else {
			bounds = bounds.Union(img.Bounds())
		}
	}
	for i := range a.Frames {
		img := RenderImage(a, i, 2, zoom)
		canvas := image.NewRGBA(bounds)
		draw.Draw(canvas, img.Bounds(), img, image.Point{}, draw.Over)
		pm := image.NewPaletted(bounds, palette)
		draw.Draw(pm, bounds, canvas, image.Point{}, draw.Src)
		frames = append(frames, pm)
		delay := a.Frames[i].Duration / 10
		if delay < 2 {
			delay = 2
		}
		delays = append(delays, delay)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, &gif.GIF{Image: frames, Delay: delays, LoopCount: 0}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
