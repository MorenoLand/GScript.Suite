package ui

import (
	"image"
	"image/color"
	"path"
	"strings"
	"sync"

	"gioui.org/font"
	giofont "gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"golang.org/x/image/math/fixed"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/theme"
)

// Fonts is the application font registry and text shaper.
type Fonts struct {
	Shaper  *text.Shaper
	Faces   []text.FontFace
	byAlias map[string]giofont.Font
	glyphs  []text.Glyph
}

var (
	fontsOnce sync.Once
	fontsVal  *Fonts
)

// FontsDefault returns the process-wide shaper with every bundled typeface.
func FontsDefault() *Fonts {
	fontsOnce.Do(func() {
		fontsVal = loadFonts()
	})
	return fontsVal
}

type fontSpec struct {
	File   string
	Alias  []string
	Weight font.Weight
	Style  font.Style
}

func loadFonts() *Fonts {
	specs := []fontSpec{
		{"chevyray.ttf", []string{"chevyray", "monospace"}, font.Normal, font.Regular},
		{"chevyrayOeuf.ttf", []string{"chevyrayOeuf"}, font.Normal, font.Regular},
		{"tempus-sans-itc.ttf", []string{"Tempus Sans ITC", "TempusSansITC"}, font.Normal, font.Regular},
		{"Silkscreen-Regular.ttf", []string{"Silkscreen"}, font.Normal, font.Regular},
		{"Silkscreen-Bold.ttf", []string{"Silkscreen"}, font.Bold, font.Regular},
		{"PressStart2P-Regular.ttf", []string{"PressStart2P"}, font.Normal, font.Regular},
	}
	f := &Fonts{byAlias: map[string]giofont.Font{}}
	for _, spec := range specs {
		data, err := assets.FontData(spec.File)
		if err != nil {
			continue
		}
		face, err := opentype.Parse(data)
		if err != nil {
			continue
		}
		meta := face.Font()
		meta.Weight = spec.Weight
		meta.Style = spec.Style
		for _, alias := range spec.Alias {
			m := meta
			m.Typeface = giofont.Typeface(alias)
			f.Faces = append(f.Faces, text.FontFace{Font: m, Face: face})
			if _, exists := f.byAlias[strings.ToLower(alias)]; !exists {
				f.byAlias[strings.ToLower(alias)] = m
			}
		}
	}
	// The reference web build used Arial for canvas labels such as the Gani
	// timeline ruler and frame numbers. Expose the Go regular faces under the
	// Arial/Helvetica aliases so those labels keep a proportional sans face.
	var arial giofont.Font
	for _, ff := range gofont.Regular() {
		m := ff.Font
		m.Typeface = giofont.Typeface("Arial")
		f.Faces = append(f.Faces, text.FontFace{Font: m, Face: ff.Face})
		if m.Weight == font.Normal && m.Style == font.Regular {
			arial = m
		}
	}
	if arial.Typeface != "" {
		for _, alias := range []string{"arial", "helvetica", "sans-serif"} {
			if _, exists := f.byAlias[alias]; !exists {
				f.byAlias[alias] = arial
			}
		}
	}
	f.Shaper = text.NewShaper(text.WithCollection(f.Faces))
	return f
}

// Face returns a registered face with the given alias.
func (f *Fonts) Face(alias string) giofont.Font {
	if m, ok := f.byAlias[strings.ToLower(alias)]; ok {
		return m
	}
	return giofont.Font{Typeface: giofont.Typeface(alias)}
}

// TextAlign mirrors text.Alignment without leaking the package everywhere.
type TextAlign int

const (
	AlignStart TextAlign = iota
	AlignCenter
	AlignEnd
)

// Text draws a single- or multi-line string at the current transform origin and
// returns its measured size in pixels.
func (f *Fonts) Text(gtx layout.Context, s string, size unit.Sp, typeface string, col color.NRGBA, maxWidth int, align TextAlign) image.Point {
	ops := gtx.Ops
	if s == "" || size <= 0 {
		return image.Point{}
	}
	px := gtx.Metric.Sp(size)
	if px < 1 {
		px = 1
	}
	const unbounded = 1 << 20
	if maxWidth <= 0 || maxWidth > unbounded {
		maxWidth = unbounded
	}
	ta := text.Start
	switch align {
	case AlignCenter:
		ta = text.Middle
	case AlignEnd:
		ta = text.End
	}
	// Gio aligns within MinWidth, not MaxWidth. Without this, Middle/End are
	// no-ops for a single line because the align width collapses to the line's
	// own width (visible with the Arial timeline labels).
	minWidth := 0
	if align != AlignStart && maxWidth < unbounded {
		minWidth = maxWidth
	}
	params := text.Parameters{
		Font:             f.Face(typeface),
		PxPerEm:          fixed.I(px),
		Alignment:        ta,
		MinWidth:         minWidth,
		MaxWidth:         maxWidth,
		WrapPolicy:       text.WrapWords,
		DisableSpaceTrim: true,
	}
	sh := f.Shaper
	sh.LayoutString(params, s)
	glyphs := f.glyphs[:0]
	for {
		g, ok := sh.NextGlyph()
		if !ok {
			break
		}
		glyphs = append(glyphs, g)
	}
	if f.glyphs = glyphs; len(glyphs) == 0 {
		return image.Point{Y: px}
	}
	width := 0
	maxY := int32(0)
	// Group glyphs by baseline so that each line can be shaped separately.
	for start, end := 0, 0; start < len(glyphs); start = end {
		y := glyphs[start].Y
		for end = start; end < len(glyphs) && glyphs[end].Y == y; end++ {
		}
		// Drop zero-width paragraph marker glyphs; they break path shaping.
		vg := glyphs[start:start]
		for _, g := range glyphs[start:end] {
			if g.Advance > 0 || g.Bounds.Max.X-g.Bounds.Min.X > 0 {
				vg = append(vg, g)
			}
			if x := (g.X + g.Advance).Ceil(); x > width {
				width = x
			}
			if bottom := int(g.Y) + g.Descent.Ceil(); bottom > int(maxY) {
				maxY = int32(bottom)
			}
		}
		if len(vg) == 0 {
			continue
		}
		shape := sh.Shape(vg)
		// Shape emits a path relative to the first glyph, so re-apply the
		// line's alignment offset (Middle/End) when painting it.
		off := op.Offset(image.Pt(int(vg[0].X.Round()), int(y))).Push(ops)
		paint.FillShape(ops, theme.Map(col), clip.Outline{Path: shape}.Op())
		off.Pop()
	}
	if width == 0 {
		width = 1
	}
	// Add a little extra vertical room for descenders and the pixel font.
	height := int(maxY) + 1
	if height < px {
		height = px
	}
	return image.Pt(width, height)
}

// TextLines draws a string that may contain newlines, honouring each line.
func (f *Fonts) TextLines(gtx layout.Context, s string, size unit.Sp, typeface string, col color.NRGBA, maxWidth int, align TextAlign) image.Point {
	return f.Text(gtx, s, size, typeface, col, maxWidth, align)
}

// Measure returns the size of a string without drawing it.
func (f *Fonts) Measure(gtx layout.Context, s string, size unit.Sp, typeface string, maxWidth int, align TextAlign) image.Point {
	key := measureKey{f, s, gtx.Metric.Sp(size), typeface, maxWidth, align}
	if pt, ok := measured[key]; ok {
		return pt
	}
	m := op.Record(gtx.Ops)
	pt := f.Text(gtx, s, size, typeface, color.NRGBA{A: 0}, maxWidth, align)
	m.Stop()
	if len(measured) >= 8192 {
		clear(measured)
	}
	measured[key] = pt
	return pt
}

type measureKey struct {
	fonts    *Fonts
	s        string
	px       int
	typeface string
	maxWidth int
	align    TextAlign
}

var measured = map[measureKey]image.Point{}

// Wrap breaks a string into lines no wider than width pixels.
func (f *Fonts) Wrap(gtx layout.Context, s string, size unit.Sp, typeface string, width int) []string {
	if width <= 0 {
		return []string{s}
	}
	var out []string
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		cur := words[0]
		for _, w := range words[1:] {
			next := cur + " " + w
			if f.Measure(gtx, next, size, typeface, 1<<20, AlignStart).X <= width {
				cur = next
			} else {
				out = append(out, cur)
				cur = w
			}
		}
		out = append(out, cur)
	}
	return out
}

// WrapFast breaks a string into lines no wider than width pixels using cached
// per-rune advances. The bundled pixel faces are unkerned, so summing advances
// reproduces the shaper's line breaks while avoiding the repeated full-string
// shaping that makes Wrap prohibitively slow for long documents in WebAssembly.
func (f *Fonts) WrapFast(gtx layout.Context, s string, size unit.Sp, typeface string, width int) []string {
	if width <= 0 {
		return []string{s}
	}
	px := gtx.Metric.Sp(size)
	if px < 1 {
		px = 1
	}
	adv := f.advanceTable(px, typeface)
	space := int((adv(' ') + 32) >> 6)
	budget := width
	// Chrome lays out hinted glyphs on integer pixel advances at DPR 1, which
	// is the geometry the old HTML build used. Rounding here reproduces those
	// break points even though Gio keeps fractional advances. ChevyRay has no
	// dash glyphs, so the old page fell back to a 7px face for U+2013/U+2014.
	advance := func(r rune) int {
		if r == '\u2013' || r == '\u2014' {
			return 7
		}
		return int((adv(r) + 32) >> 6)
	}
	var out []string
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		curWidth := 0
		cur := words[0]
		for _, r := range cur {
			curWidth += advance(r)
		}
		for _, w := range words[1:] {
			ww := 0
			for _, r := range w {
				ww += advance(r)
			}
			if curWidth+space+ww <= budget {
				cur += " " + w
				curWidth += space + ww
			} else {
				out = append(out, cur)
				cur = w
				curWidth = ww
			}
		}
		out = append(out, cur)
	}
	return out
}

type advanceKey struct {
	typeface string
	px       int
}

var (
	advanceMu    sync.Mutex
	advanceCache = map[advanceKey]map[rune]fixed.Int26_6{}
)

func (f *Fonts) advanceTable(px int, typeface string) func(rune) fixed.Int26_6 {
	key := advanceKey{typeface: strings.ToLower(typeface), px: px}
	advanceMu.Lock()
	table, ok := advanceCache[key]
	if !ok {
		table = make(map[rune]fixed.Int26_6, 96)
		for r := rune(32); r < 127; r++ {
			table[r] = f.shapeAdvance(px, typeface, string(r))
		}
		advanceCache[key] = table
	}
	advanceMu.Unlock()
	return func(r rune) fixed.Int26_6 {
		advanceMu.Lock()
		w, ok := table[r]
		advanceMu.Unlock()
		if ok {
			return w
		}
		w = f.shapeAdvance(px, typeface, string(r))
		advanceMu.Lock()
		table[r] = w
		advanceMu.Unlock()
		return w
	}
}

func (f *Fonts) shapeAdvance(px int, typeface, s string) fixed.Int26_6 {
	params := text.Parameters{
		Font:             f.Face(typeface),
		PxPerEm:          fixed.I(px),
		MaxWidth:         1 << 20,
		WrapPolicy:       text.WrapWords,
		DisableSpaceTrim: true,
	}
	f.Shaper.LayoutString(params, s)
	total := fixed.Int26_6(0)
	for {
		g, ok := f.Shaper.NextGlyph()
		if !ok {
			break
		}
		total += g.Advance
	}
	return total
}

// FontPath is a helper for callers that need the embedded path of a font.
func FontPath(name string) string { return path.Join("fonts", name) }
