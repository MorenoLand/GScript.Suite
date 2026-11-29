package assets

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/gif"
	"strings"
)

type GIFAnimation struct {
	Frames []image.Image
	Delays []int
}

var gifCache = map[string]*GIFAnimation{}
var gifErr = map[string]error{}

// GIF decodes every frame of an embedded animated GIF and composites disposal.
func GIF(name string) (*GIFAnimation, error) {
	name = filepathSlash(name)
	if a, ok := gifCache[name]; ok {
		return a, nil
	}
	if err, ok := gifErr[name]; ok {
		return nil, err
	}
	data, err := Read(name)
	if err != nil {
		gifErr[name] = err
		return nil, err
	}
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		gifErr[name] = err
		return nil, err
	}
	if len(g.Image) == 0 {
		err = errors.New("gif has no frames")
		gifErr[name] = err
		return nil, err
	}
	canvas := image.NewRGBA(image.Rect(0, 0, g.Config.Width, g.Config.Height))
	out := &GIFAnimation{Frames: make([]image.Image, len(g.Image)), Delays: make([]int, len(g.Image))}
	var restore *image.RGBA
	for i, frame := range g.Image {
		if i > 0 && g.Disposal[i-1] == gif.DisposalPrevious && restore != nil {
			canvas = restore
			restore = nil
		}
		if i > 0 && g.Disposal[i-1] == gif.DisposalBackground {
			r := g.Image[i-1].Bounds()
			draw.Draw(canvas, r, image.Transparent, image.Point{}, draw.Src)
		}
		if g.Disposal[i] == gif.DisposalPrevious {
			restore = cloneRGBA(canvas)
		}
		draw.Draw(canvas, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
		out.Frames[i] = cloneRGBA(canvas)
		Retain(out.Frames[i])
		d := 10
		if i < len(g.Delay) {
			d = g.Delay[i] * 10
		}
		if d <= 0 {
			d = 10
		}
		out.Delays[i] = d
	}
	gifCache[name] = out
	return out, nil
}

// FrameAt returns the frame visible at elapsed milliseconds.
func (g *GIFAnimation) FrameAt(ms float64) int {
	if g == nil || len(g.Frames) == 0 {
		return 0
	}
	total := 0
	for _, d := range g.Delays {
		total += d
	}
	if total <= 0 {
		return 0
	}
	t := int(ms) % total
	for i, d := range g.Delays {
		if t < d {
			return i
		}
		t -= d
	}
	return len(g.Frames) - 1
}

func IsGIF(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".gif")
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}
