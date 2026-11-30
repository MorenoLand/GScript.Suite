package app

import (
	"image"
	"strconv"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/particle"
)

// particleTextSize is the pixel size of particle text at zoom 1.
const particleTextSize = 24

var particleFaces = map[string]font.Face{}
var particleTexts = map[string]*image.RGBA{}
var particleGanis = map[string]*gani.Animation{}
var particleGaniFrames = map[string]particleGaniFrame{}

type particleGaniFrame struct {
	image *image.RGBA
	box   image.Rectangle
}

func particleFace(name, style string) font.Face {
	bold, italic := strings.Contains(style, "b"), strings.Contains(style, "i")
	name = strings.ToLower(name)
	key := name + "|" + strconv.FormatBool(bold) + strconv.FormatBool(italic)
	if face := particleFaces[key]; face != nil {
		return face
	}
	file := ""
	switch {
	case strings.Contains(name, "tempus"):
		file = "tempus-sans-itc.ttf"
	case strings.Contains(name, "silkscreen") && bold:
		file = "Silkscreen-Bold.ttf"
	case strings.Contains(name, "silkscreen"):
		file = "Silkscreen-Regular.ttf"
	case strings.Contains(name, "pressstart"):
		file = "PressStart2P-Regular.ttf"
	case strings.Contains(name, "chevyray"):
		file = "chevyray.ttf"
	}
	data := goregular.TTF
	switch {
	case bold && italic:
		data = gobolditalic.TTF
	case bold:
		data = gobold.TTF
	case italic:
		data = goitalic.TTF
	}
	if own, err := assets.FontData(file); file != "" && err == nil {
		data = own
	}
	var face font.Face = basicfont.Face7x13
	if parsed, err := opentype.Parse(data); err == nil {
		if made, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: particleTextSize, DPI: 72, Hinting: font.HintingFull}); err == nil {
			face = made
		}
	}
	particleFaces[key] = face
	return face
}

// particleText is the white coverage mask of a particle's text in its font and style.
func particleText(t particle.Template) *image.RGBA {
	key := t.Font + "|" + t.Style + "|" + t.Text
	if img := particleTexts[key]; img != nil {
		return img
	}
	face := particleFace(t.Font, t.Style)
	metrics := face.Metrics()
	img := image.NewRGBA(image.Rect(0, 0, max(1, font.MeasureString(face, t.Text).Ceil()), max(1, (metrics.Ascent+metrics.Descent).Ceil())))
	(&font.Drawer{Dst: img, Src: image.White, Face: face, Dot: fixed.P(0, metrics.Ascent.Ceil())}).DrawString(t.Text)
	if len(particleTexts) > 128 {
		clear(particleTexts)
	}
	particleTexts[key] = img
	return img
}

// particleGani renders the frame an animation particle shows at its age, with the box it covers around the particle.
func particleGani(name string, dir int, age float64) (particleGaniFrame, string) {
	if !strings.HasSuffix(strings.ToLower(name), ".gani") {
		name += ".gani"
	}
	an, tried := particleGanis[name]
	if !tried {
		for _, path := range []string{"ganis/" + name, name} {
			if data, err := assets.Read(path); err == nil {
				if an, err = gani.Parse(data); err == nil {
					break
				}
			}
		}
		particleGanis[name] = an
	}
	if an == nil || len(an.Frames) == 0 {
		return particleGaniFrame{}, ""
	}
	length := func(i int) float64 { return max(1.0/120, float64(an.Frames[i].Duration)/1000) }
	total := 0.0
	for i := range an.Frames {
		total += length(i)
	}
	if an.Loop {
		for age >= total {
			age -= total
		}
	}
	frame := 0
	for ; frame < len(an.Frames)-1 && age >= length(frame); frame++ {
		age -= length(frame)
	}
	key := name + "|" + strconv.Itoa(frame) + "|" + strconv.Itoa(dir)
	if made, ok := particleGaniFrames[key]; ok {
		return made, key
	}
	img, box := gani.RenderFrame(an, frame, dir, 1)
	if len(particleGaniFrames) > 512 {
		clear(particleGaniFrames)
	}
	particleGaniFrames[key] = particleGaniFrame{img, box}
	return particleGaniFrames[key], key
}
