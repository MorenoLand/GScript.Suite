package level

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

// LayerThumb renders one whole layer into a 64 pixel square preview.
func (e *Editor) LayerThumb(layer int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{R: 0x11, G: 0x11, B: 0x11, A: 255}), image.Point{}, draw.Src)
	w, h := e.Level.Width, e.Level.Height
	if e.Tileset == nil || layer < 0 || layer >= len(e.Level.Layers) || w <= 0 || h <= 0 {
		return img
	}
	scale := math.Min(60/float64(w*16), 60/float64(h*16))
	iw, ih := int(float64(w*16)*scale), int(float64(h*16)*scale)
	ox, oy, d := (64-iw)/2, (64-ih)/2, max(1, int(math.Ceil(16*scale)))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := e.Level.Layers[layer].Tiles[y*w+x]
			if idx < 0 {
				if layer != 0 {
					continue
				}
				idx = 0
			}
			src := e.TileRect(idx)
			if !src.In(e.Tileset.Bounds()) {
				continue
			}
			at := image.Pt(ox+int(float64(x*16)*scale), oy+int(float64(y*16)*scale))
			for py := 0; py < d; py++ {
				for px := 0; px < d; px++ {
					if c := e.Tileset.At(src.Min.X+(2*px+1)*8/d, src.Min.Y+(2*py+1)*8/d); !transparent(c) {
						img.Set(at.X+px, at.Y+py, c)
					}
				}
			}
		}
	}
	edge := image.NewUniform(color.RGBA{R: 0x44, G: 0x44, B: 0x44, A: 255})
	for _, r := range []image.Rectangle{image.Rect(ox-1, oy-1, ox+iw+1, oy), image.Rect(ox-1, oy+ih, ox+iw+1, oy+ih+1), image.Rect(ox-1, oy, ox, oy+ih), image.Rect(ox+iw, oy, ox+iw+1, oy+ih)} {
		draw.Draw(img, r, edge, image.Point{}, draw.Src)
	}
	return img
}

func transparent(c color.Color) bool {
	_, _, _, a := c.RGBA()
	return a == 0
}
