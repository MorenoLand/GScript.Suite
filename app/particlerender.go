package app

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"math"
	"strings"
	"time"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/particle"
)

type particleAnimation struct {
	frames []*image.RGBA
	ends   []int
}

var particleAnimations = map[string]*particleAnimation{}

// particleGif decodes an animated particle image, turning its dark pixels into transparency.
func particleGif(data []byte) *particleAnimation {
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil || len(g.Image) == 0 {
		return nil
	}
	canvas := image.NewNRGBA(image.Rect(0, 0, g.Config.Width, g.Config.Height))
	out, elapsed := &particleAnimation{}, 0
	wipe := func(r image.Rectangle) {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				canvas.SetNRGBA(x, y, color.NRGBA{})
			}
		}
	}
	for i, frame := range g.Image {
		disposal := byte(0)
		if i < len(g.Disposal) {
			disposal = g.Disposal[i]
		}
		if i > 0 && g.Disposal[i-1] < gif.DisposalBackground {
			for _, c := range g.Image[i-1].Palette {
				if _, _, _, alpha := c.RGBA(); alpha == 0 {
					wipe(g.Image[i-1].Rect)
					break
				}
			}
		}
		restore := append([]byte(nil), canvas.Pix...)
		for y := frame.Rect.Min.Y; y < frame.Rect.Max.Y; y++ {
			for x := frame.Rect.Min.X; x < frame.Rect.Max.X; x++ {
				c := color.NRGBAModel.Convert(frame.At(x, y)).(color.NRGBA)
				bright := float64(max(c.R, c.G, c.B))
				if c.A == 0 || bright < 24 {
					continue
				}
				white := max(0, min(0.65, (bright-80)/175))
				lift := func(v uint8) uint8 { return uint8(math.Round(float64(v) + (255-float64(v))*white)) }
				canvas.SetNRGBA(x, y, color.NRGBA{lift(c.R), lift(c.G), lift(c.B), uint8(math.Round(math.Pow(max(0, min(1, (bright-32)/160)), 1.35) * 255))})
			}
		}
		shown := image.NewRGBA(canvas.Rect)
		for y := range canvas.Rect.Dy() {
			for x := range canvas.Rect.Dx() {
				shown.Set(x, y, canvas.NRGBAAt(x, y))
			}
		}
		delay := 100
		if i < len(g.Delay) && g.Delay[i] > 0 {
			delay = g.Delay[i] * 10
		}
		elapsed += max(1000/30, delay)
		out.frames, out.ends = append(out.frames, shown), append(out.ends, elapsed)
		switch disposal {
		case gif.DisposalBackground:
			wipe(frame.Rect)
		case gif.DisposalPrevious:
			copy(canvas.Pix, restore)
		}
	}
	return out
}

func particleImage(name string) image.Image {
	if name == "" {
		return nil
	}
	gifName := strings.HasSuffix(strings.ToLower(name), ".gif")
	if anim, ok := particleAnimations[name]; ok && anim != nil {
		at := int(time.Now().UnixMilli() % int64(anim.ends[len(anim.ends)-1]))
		for i, end := range anim.ends {
			if at < end {
				return anim.frames[i]
			}
		}
		return anim.frames[len(anim.frames)-1]
	}
	for _, cand := range []string{"images/particleemu/" + name, "images/" + name, name} {
		if gifName {
			if _, tried := particleAnimations[name]; !tried {
				if data, err := assets.Read(cand); err == nil {
					if anim := particleGif(data); anim != nil {
						particleAnimations[name] = anim
						return anim.frames[0]
					}
				}
			}
		}
		if img, err := assets.Image(cand); err == nil && img != nil {
			return img
		}
	}
	return nil
}

func insidePolygon(points []float64, x, y float64) (inside bool) {
	for i, j := 0, len(points)/2-1; i < len(points)/2; j, i = i, i+1 {
		ax, ay, bx, by := points[i*2]*16, points[i*2+1]*16, points[j*2]*16, points[j*2+1]*16
		if (ay > y) != (by > y) && x < (bx-ax)*(y-ay)/(by-ay)+ax {
			inside = !inside
		}
	}
	return inside
}

type particleScaled struct {
	tex   *image.RGBA
	scale uint32
}

var particleScaledTexels = map[particleScaled][]uint32{}

func particleTexels(tex *image.RGBA, scale uint32) []uint32 {
	key := particleScaled{tex, scale}
	if texels := particleScaledTexels[key]; texels != nil {
		return texels
	}
	texels := make([]uint32, 0, tex.Rect.Dx()*tex.Rect.Dy())
	for y := range tex.Rect.Dy() {
		for x := range tex.Rect.Dx() {
			c := tex.Pix[y*tex.Stride+x*4:]
			texels = append(texels, binary.LittleEndian.Uint32([]byte{byte(uint32(c[0]) * scale / 255), byte(uint32(c[1]) * scale / 255), byte(uint32(c[2]) * scale / 255), byte(uint32(c[3]) * scale / 255)}))
		}
	}
	if len(particleScaledTexels) > 2048 {
		clear(particleScaledTexels)
	}
	particleScaledTexels[key] = texels
	return texels
}

// particleSpan is the pair of texels along one axis that a pixel samples, with the second one's weight out of 256.
type particleSpan struct {
	i, j int
	t    uint32
}

func particleEnlarged(zx, zy float64) bool { return math.Abs(zx) > 1 || math.Abs(zy) > 1 }

func particleAxis(pos float64, size int, smooth bool) particleSpan {
	if !smooth {
		i := min(int(pos), size-1)
		return particleSpan{i, i, 0}
	}
	pos -= 0.5
	i := int(math.Floor(pos))
	return particleSpan{max(0, min(i, size-1)), max(0, min(i+1, size-1)), uint32((pos - float64(i)) * 256)}
}

// particleLerp blends two packed premultiplied pixels, t out of 256 towards the second.
func particleLerp(a, b, t uint32) uint32 {
	low := ((a&0x00ff00ff)*(256-t) + (b&0x00ff00ff)*t) >> 8 & 0x00ff00ff
	return low | ((a>>8&0x00ff00ff)*(256-t)+(b>>8&0x00ff00ff)*t)&0xff00ff00
}

func particleSample(u, v float64, w, h int, smooth bool, at func(x, y int) uint32) uint32 {
	a, b := particleAxis(u, w, smooth), particleAxis(v, h, smooth)
	if !smooth {
		return at(a.i, b.i)
	}
	return particleLerp(particleLerp(at(a.i, b.i), at(a.j, b.i), a.t), particleLerp(at(a.i, b.j), at(a.j, b.j), a.t), b.t)
}

// drawParticles paints a system with its emitter coordinates starting at the given pixel and scaled by view.
func drawParticles(img *image.RGBA, system *particle.System, originX, originY, view float64) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	var sprites []particleSprite
	flush := func() {
		addParticleSprites(img, sprites)
		sprites = sprites[:0]
	}
	defer flush()
	system.Each(func(pt *particle.Particle, single bool) {
		unit := func(v float64) float64 {
			if single {
				return float64(uint8(int(math.Round(max(0, v)*255)))) / 255
			}
			return clamp01(v)
		}
		alpha := unit(pt.CurAlpha)
		zx, zy := pt.CurZoom*pt.StretchX*view, pt.CurZoom*pt.StretchY*view
		if pt.CurZoom <= 0 || pt.CurAlpha <= 0 || alpha <= 0 || zx == 0 || zy == 0 {
			return
		}
		smooth := particleEnlarged(zx, zy)
		red, green, blue := unit(pt.CurRed), unit(pt.CurGreen), unit(pt.CurBlue)
		cx, cy, angle := originX+pt.X*16*view, originY+(pt.Y-pt.Z)*16*view, -pt.CurRotation
		var x0, y0, x1, y1 float64
		var sample func(u, v float64) color.RGBA
		var tex *image.RGBA
		solid := color.RGBA{uint8(255 * red), uint8(255 * green), uint8(255 * blue), 255}
		shadowed := false
		// place pivots a picture of the given box on its centre, or on the particle's own centre.
		place := func(left, top, width, height, centerX, centerY float64) {
			if pt.OwnCenter {
				centerX, centerY = pt.Center[0], pt.Center[1]
			}
			x0, y0 = left-centerX, top-centerY
			x1, y1, angle = x0+width, y0+height, pt.CurRotation
			cx, cy = cx+centerX*view, cy+centerY*view
		}
		if pt.Ani != "" {
			frame, key := particleGani(pt.Ani, pt.Dir, pt.Age)
			if frame.image == nil {
				return
			}
			place(float64(frame.box.Min.X), float64(frame.box.Min.Y), float64(frame.image.Rect.Dx()), float64(frame.image.Rect.Dy()), 24, 24)
			tex = particleTinted(frame.image, key, red, green, blue, 1)
		} else if source := particleImage(pt.Image); source != nil {
			name := pt.Image
			if cut, ok := source.(interface {
				SubImage(image.Rectangle) image.Image
			}); ok && pt.Part[2] > 0 && pt.Part[3] > 0 {
				whole := source.Bounds()
				area := image.Rect(pt.Part[0], pt.Part[1], pt.Part[0]+pt.Part[2], pt.Part[1]+pt.Part[3]).Add(whole.Min).Intersect(whole)
				if area.Empty() {
					return
				}
				source, name = cut.SubImage(area), fmt.Sprintf("%s|%v", name, area)
			}
			b := source.Bounds()
			place(0, 0, float64(b.Dx()), float64(b.Dy()), float64(b.Dx())/2, float64(b.Dy())/2)
			if strings.HasSuffix(strings.ToLower(pt.Image), ".gif") {
				at := func(x, y int) uint32 {
					c := color.RGBAModel.Convert(source.At(b.Min.X+x, b.Min.Y+y)).(color.RGBA)
					return binary.LittleEndian.Uint32([]byte{uint8(float64(c.R) * red), uint8(float64(c.G) * green), uint8(float64(c.B) * blue), c.A})
				}
				sample = func(u, v float64) color.RGBA {
					n := particleSample(u-x0, v-y0, b.Dx(), b.Dy(), smooth, at)
					return color.RGBA{byte(n), byte(n >> 8), byte(n >> 16), byte(n >> 24)}
				}
			} else {
				tex = particleTinted(source, name, red, green, blue, 1)
			}
		} else if len(pt.Polygon) >= 6 {
			for i := 0; i+1 < len(pt.Polygon); i += 2 {
				x0, y0, x1, y1 = min(x0, pt.Polygon[i]*16), min(y0, pt.Polygon[i+1]*16), max(x1, pt.Polygon[i]*16), max(y1, pt.Polygon[i+1]*16)
			}
			sample = func(u, v float64) color.RGBA {
				if insidePolygon(pt.Polygon, u, v) {
					return solid
				}
				return color.RGBA{}
			}
		} else if pt.Text != "" {
			mask := particleText(pt.Template)
			width, height := float64(mask.Rect.Dx()), float64(mask.Rect.Dy())
			partX, partY, partW, partH := float64(pt.Part[0]), float64(pt.Part[1]), float64(pt.Part[2]), float64(pt.Part[3])
			textX, textY, pivotX, pivotY, boxed := 0.0, 0.0, 0.0, 0.0, partW > 0 && partH > 0
			switch {
			case pt.OwnCenter:
				pivotX, pivotY = pt.Center[0], pt.Center[1]
				textX, textY = -pivotX, -pivotY
			case strings.Contains(pt.Style, "c"):
				textX = -width / 2
				if boxed {
					pivotX, pivotY, textY = partW/2, partH/2, -height/2
				}
			case strings.Contains(pt.Style, "r"):
				textX = -width
				if boxed {
					pivotX = partW
				}
			}
			cx, cy = cx+(pivotX-partX)*view, cy+(pivotY-partY)*view
			shiftX, shiftY, tint := 1.0, 1.0, [4]float64{0, 0, 0, 1}
			if pt.CustomShadow {
				shiftX, shiftY, tint = pt.Shift[0], pt.Shift[1], pt.Tint
			}
			if !pt.Shadow {
				shiftX, shiftY = 0, 0
			}
			shadowed = pt.Shadow
			x0, y0, x1, y1 = textX+min(0, shiftX), textY+min(0, shiftY), textX+width+max(0, shiftX), textY+height+max(0, shiftY)
			coverage := func(u, v float64) float64 {
				return float64(mask.RGBAAt(int(math.Floor(u)), int(math.Floor(v))).A)
			}
			sample = func(u, v float64) color.RGBA {
				u, v = u-textX, v-textY
				a := coverage(u, v)
				r, g, b, under := a*red, a*green, a*blue, 0.0
				if shadowed {
					under = coverage(u-shiftX, v-shiftY) * clamp01(tint[3]) * (1 - a/255)
				}
				return color.RGBA{uint8(r + under*clamp01(tint[0])), uint8(g + under*clamp01(tint[1])), uint8(b + under*clamp01(tint[2])), uint8(a + under)}
			}
		} else {
			return
		}
		cosA, sinA := math.Cos(angle), math.Sin(angle)
		left, top, right, bottom := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, corner := range [4][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
			sx, sy := corner[0]*zx, corner[1]*zy
			px, py := cx+sx*cosA-sy*sinA, cy+sx*sinA+sy*cosA
			left, top, right, bottom = min(left, px), min(top, py), max(right, px), max(bottom, py)
		}
		scale := uint32(math.Round(alpha * 255))
		additive := !shadowed && ((pt.Mode > 0 && pt.Mode < 1) || pt.Mode == 3 || (pt.Mode == 0 && pt.CurAlpha > 0))
		ux, uy, vx, vy := cosA/zx, sinA/zx, -sinA/zy, cosA/zy
		first, last := max(0, int(math.Floor(left))), min(w, int(math.Ceil(right)))
		from, to := max(0, int(math.Floor(top))), min(h, int(math.Ceil(bottom)))
		if additive && tex != nil && angle == 0 && x0 == -x1 && y0 == -y1 {
			sprites = append(sprites, particleSprite{particleTexels(tex, scale), tex.Rect.Size(), cx, cy, zx, zy, image.Rect(first, from, last, to)})
			return
		}
		flush()
		texel := func(x, y int) uint32 { return binary.LittleEndian.Uint32(tex.Pix[y*tex.Stride+x*4:]) }
		for y := from; y < to; y++ {
			dy := float64(y) + 0.5 - cy
			rowU, rowV, row := dy*uy, dy*vy, img.Pix[y*img.Stride:y*img.Stride+w*4]
			for x := first; x < last; x++ {
				dx := float64(x) + 0.5 - cx
				u, v := dx*ux+rowU, dx*vx+rowV
				if u < x0 || u >= x1 || v < y0 || v >= y1 {
					continue
				}
				dst := row[x*4 : x*4+4 : x*4+4]
				if additive && binary.LittleEndian.Uint32(dst) == math.MaxUint32 {
					continue
				}
				var c color.RGBA
				if tex != nil {
					n := particleSample(u-x0, v-y0, tex.Rect.Dx(), tex.Rect.Dy(), smooth, texel)
					c = color.RGBA{byte(n), byte(n >> 8), byte(n >> 16), byte(n >> 24)}
				} else {
					c = sample(u, v)
				}
				if c.A == 0 {
					continue
				}
				r, g, b, a := uint32(c.R)*scale/255, uint32(c.G)*scale/255, uint32(c.B)*scale/255, uint32(c.A)*scale/255
				if additive {
					dst[0], dst[1], dst[2], dst[3] = byte(min(uint32(dst[0])+r, 255)), byte(min(uint32(dst[1])+g, 255)), byte(min(uint32(dst[2])+b, 255)), byte(min(uint32(dst[3])+a, 255))
				} else {
					blendParticlePixel(dst, []byte{byte(r), byte(g), byte(b), byte(a)}, pt.Mode)
				}
			}
		}
	})
}
