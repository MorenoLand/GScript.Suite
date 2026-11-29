// Package theme defines the GSuite design tokens. Values are taken directly
// from css/global.css and example-theme.css in the Wails tree.
package theme

import (
	"image/color"

	"gioui.org/unit"
)

// Palette is one complete set of design tokens.
type Palette struct {
	Name string

	WindowBg    color.NRGBA
	TitleBar    color.NRGBA
	TitleText   color.NRGBA
	ChromeText  color.NRGBA
	ChromeHover color.NRGBA
	CloseHover  color.NRGBA
	TitleBorder color.NRGBA

	Panel       color.NRGBA
	PanelHeader color.NRGBA
	PanelDark   color.NRGBA
	PanelRaised color.NRGBA

	Border      color.NRGBA
	BorderLight color.NRGBA
	BorderHover color.NRGBA

	Text      color.NRGBA
	TextDim   color.NRGBA
	TextFaint color.NRGBA
	TextOn    color.NRGBA

	Accent      color.NRGBA
	AccentHover color.NRGBA
	AccentDark  color.NRGBA

	TabText       color.NRGBA
	TabActiveText color.NRGBA
	TabHoverBg    color.NRGBA
	TabActiveBg   color.NRGBA

	CanvasVoid color.NRGBA
	CanvasGrid color.NRGBA

	ScrollTrack color.NRGBA
	ScrollThumb color.NRGBA

	DialogBg    color.NRGBA
	DialogTitle color.NRGBA
	Overlay     color.NRGBA

	Error   color.NRGBA
	Success color.NRGBA
	Warning color.NRGBA

	TooltipBg     color.NRGBA
	TooltipText   color.NRGBA
	TooltipBorder color.NRGBA

	SelectionBg color.NRGBA
	SelectionFg color.NRGBA

	SliderTrack color.NRGBA
	SliderThumb color.NRGBA

	InputBg      color.NRGBA
	InputText    color.NRGBA
	InputBorder  color.NRGBA
	InputFocus   color.NRGBA
	Placeholder  color.NRGBA
	CheckboxMark color.NRGBA

	MenuBg     color.NRGBA
	MenuHover  color.NRGBA
	MenuText   color.NRGBA
	MenuBorder color.NRGBA

	FrameBg        color.NRGBA
	FrameSelected  color.NRGBA
	FrameMulti     color.NRGBA
	Divider        color.NRGBA
	RulerBg        color.NRGBA
	RulerTick      color.NRGBA
	RulerText      color.NRGBA
	SpriteBg       color.NRGBA
	SpriteSelected color.NRGBA
}

// Metrics mirror the sizes in global.css at 1x.
type Metrics struct {
	TitleBarHeight unit.Dp
	WinButtonWidth unit.Dp
	ToolbarHeight  unit.Dp
	TabHeight      unit.Dp
	StatusHeight   unit.Dp
	LeftPanel      unit.Dp
	RightPanel     unit.Dp
	Splitter       unit.Dp
	BodySize       unit.Sp
	SmallSize      unit.Sp
	TitleSize      unit.Sp
	FontName       string
	PixelFont      string
	FontStyle      int
}

func rgb(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

func rgba(v uint32, a uint8) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: a}
}

// Default is the stock GSuite theme from global.css.
var Default = Palette{
	Name: "Default",

	FrameBg:        rgb(0x8b0000),
	FrameSelected:  rgb(0x006400),
	FrameMulti:     rgb(0x00456b),
	Divider:        rgb(0x404040),
	RulerBg:        rgb(0x808080),
	RulerTick:      rgb(0xe0e0e0),
	RulerText:      rgb(0xffffff),
	SpriteBg:       rgb(0x353535),
	SpriteSelected: rgb(0x00ff00),

	WindowBg:    rgb(0x1a1a1a),
	TitleBar:    rgb(0x1e1e1f),
	TitleText:   rgb(0xc8c8cc),
	ChromeText:  rgb(0x9a9a9e),
	ChromeHover: rgb(0x3a3a3e),
	CloseHover:  rgb(0xc42b1c),
	TitleBorder: rgb(0x111111),

	Panel:       rgb(0x2b2b2b),
	PanelHeader: rgb(0x353535),
	PanelDark:   rgb(0x1a1a1a),
	PanelRaised: rgb(0x404040),

	Border:      rgb(0x0a0a0a),
	BorderLight: rgb(0x404040),
	BorderHover: rgb(0x555555),

	Text:      rgb(0xe0e0e0),
	TextDim:   rgb(0x888888),
	TextFaint: rgb(0x666666),
	TextOn:    rgb(0xffffff),

	Accent:      rgb(0x4a9eff),
	AccentHover: rgb(0x3a74a6),
	AccentDark:  rgb(0x2a6496),

	TabText:       rgb(0x888888),
	TabActiveText: rgb(0xe0e0e0),
	TabHoverBg:    rgba(0xffffff, 0x0d),
	TabActiveBg:   rgb(0x2b2b2b),

	CanvasVoid: rgb(0x006400),
	CanvasGrid: rgb(0x000000),

	ScrollTrack: rgb(0x1a1a1a),
	ScrollThumb: rgb(0x555555),

	DialogBg:    rgb(0x2b2b2b),
	DialogTitle: rgb(0x1e1e1e),
	// Gio blends in linear RGB while the reference browser blends in sRGB.
	// This alpha reproduces the reference 70% black overlay on screen.
	Overlay: rgba(0x000000, 0xb3),

	Error:   rgb(0xff6b6b),
	Success: rgb(0x44ff88),
	Warning: rgb(0xffcc44),

	TooltipBg:     rgb(0x1a1a1a),
	TooltipText:   rgb(0xe0e0e0),
	TooltipBorder: rgb(0x555555),

	SelectionBg: rgb(0x2a6496),
	SelectionFg: rgb(0xffffff),

	SliderTrack: rgb(0x2b2d31),
	SliderThumb: rgb(0x2b2d31),

	InputBg:      rgb(0x1a1a1a),
	InputText:    rgb(0xe0e0e0),
	InputBorder:  rgb(0x404040),
	InputFocus:   rgb(0x4a9eff),
	Placeholder:  rgb(0x666666),
	CheckboxMark: rgb(0xe0e0e0),

	MenuBg:     rgb(0x2b2b2b),
	MenuHover:  rgb(0x404040),
	MenuText:   rgb(0xe0e0e0),
	MenuBorder: rgb(0x404040),
}

// Neon is the bundled Neon Synthwave example theme.
var Neon = Palette{
	Name: "Neon Synthwave",

	WindowBg:      rgb(0x0a0010),
	TitleBar:      rgb(0x0d001a),
	TitleText:     rgb(0xcc88ff),
	ChromeText:    rgb(0x9966cc),
	ChromeHover:   rgb(0x330066),
	CloseHover:    rgb(0x6b1a1a),
	TitleBorder:   rgb(0xff00ff),
	Panel:         rgb(0x0d0020),
	PanelHeader:   rgb(0x080018),
	PanelDark:     rgb(0x080015),
	PanelRaised:   rgb(0x1a003a),
	Border:        rgb(0x330055),
	BorderLight:   rgb(0x660099),
	BorderHover:   rgb(0xff00ff),
	Text:          rgb(0xe0d0ff),
	TextDim:       rgb(0xaa66ff),
	TextFaint:     rgb(0x9966cc),
	TextOn:        rgb(0x000000),
	Accent:        rgb(0xff00ff),
	AccentHover:   rgb(0xcc00ff),
	AccentDark:    rgb(0x9900ff),
	TabText:       rgb(0x9966cc),
	TabActiveText: rgb(0xff88ff),
	TabHoverBg:    rgba(0xff00ff, 0x18),
	TabActiveBg:   rgb(0x1a0035),
	CanvasVoid:    rgb(0x050010),
	CanvasGrid:    rgb(0x440066),
	ScrollTrack:   rgb(0x0a0015),
	ScrollThumb:   rgb(0x9900ff),
	DialogBg:      rgb(0x0d0020),
	DialogTitle:   rgb(0x110022),
	Overlay:       rgba(0x0a001e, 0xd9),
	Error:         rgb(0xff4466),
	Success:       rgb(0x44ff88),
	Warning:       rgb(0xffcc44),
	TooltipBg:     rgb(0x1a0030),
	TooltipText:   rgb(0xff88ff),
	TooltipBorder: rgb(0xff00ff),
	SelectionBg:   rgb(0x550088),
	SelectionFg:   rgb(0xffffff),
	SliderTrack:   rgb(0x2b2d31),
	SliderThumb:   rgb(0xcc00ff),
	InputBg:       rgb(0x1a003a),
	InputText:     rgb(0xe0c0ff),
	InputBorder:   rgb(0x550088),
	InputFocus:    rgb(0xff00ff),
	Placeholder:   rgb(0x9966cc),
	CheckboxMark:  rgb(0xff44ff),
	MenuBg:        rgb(0x0d0020),
	MenuHover:     rgb(0x1a0035),
	MenuText:      rgb(0xcc88ff),
	MenuBorder:    rgb(0x660099),
}

// Themes is the selectable theme list. GSuite ships the stock dark chrome;
// the Neon Synthwave stylesheet is an example skin, not a built-in default.
var Themes = []*Palette{&Default}

// ThemeByName resolves a palette by name, falling back to Default.
func ThemeByName(name string) *Palette {
	for _, p := range Themes {
		if p.Name == name {
			return p
		}
	}
	return &Default
}

// MetricsDefault is the stock GSuite metric set.
var MetricsDefault = Metrics{
	TitleBarHeight: 32,
	WinButtonWidth: 46,
	ToolbarHeight:  48,
	TabHeight:      33,
	StatusHeight:   24,
	LeftPanel:      270,
	RightPanel:     300,
	Splitter:       4,
	BodySize:       12,
	SmallSize:      11,
	TitleSize:      12,
	FontName:       "chevyray",
	PixelFont:      "chevyray",
}

// WithAlpha returns c with its alpha replaced.
func WithAlpha(c color.NRGBA, a uint8) color.NRGBA { c.A = a; return c }

// Mix linearly interpolates two colours.
func Mix(a, b color.NRGBA, t float32) color.NRGBA {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	lerp := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t) }
	return color.NRGBA{R: lerp(a.R, b.R), G: lerp(a.G, b.G), B: lerp(a.B, b.B), A: lerp(a.A, b.A)}
}
