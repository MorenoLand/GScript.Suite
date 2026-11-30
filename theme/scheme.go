package theme

import "image/color"

type scheme struct{ bg, panel, border, text, hover, button, buttonHover, input, frame, selected, multi, divider uint32 }

var schemes = map[string]scheme{
	"Fusion Light":  {0xf5f5f5, 0xffffff, 0xd0d0d0, 0x1a1a1a, 0xe8e8e8, 0xffffff, 0xf0f0f0, 0xffffff, 0xc8a0a0, 0x90c090, 0x90a8c0, 0xd0d0d0},
	"Fusion Dark":   {0x1e1e1e, 0x2d2d2d, 0x0f0f0f, 0xe8e8e8, 0x3d3d3d, 0x2d2d2d, 0x3d3d3d, 0x1e1e1e, 0x5a2020, 0x1a4a1a, 0x1a2a4a, 0x0f0f0f},
	"Dark Style":    {0x1e1e1e, 0x252525, 0x3c3c3c, 0xcccccc, 0x3e3e3e, 0x252525, 0x3e3e3e, 0x1e1e1e, 0x5a2020, 0x1a4a1a, 0x1a2a4a, 0x3c3c3c},
	"Dark Orange":   {0x2a1f1a, 0x3a2f2a, 0x1a0f0a, 0xffaa55, 0x4a3f3a, 0x3a2f2a, 0x4a3f3a, 0x2a1f1a, 0x4a2a10, 0x2a3a10, 0x102a3a, 0x2a1a0a},
	"Aqua":          {0x0a1a1f, 0x1a2a2f, 0x0a0a0a, 0x55ffff, 0x2a3a3f, 0x1a2a2f, 0x2a3a3f, 0x0a1a1f, 0x1a3535, 0x0a2a1a, 0x0a1a38, 0x0a1a20},
	"Elegant Dark":  {0x1a1a1a, 0x2d2d2d, 0x404040, 0xe8e8e8, 0x3d3d3d, 0x2d2d2d, 0x3d3d3d, 0x1a1a1a, 0x5a2020, 0x1a4a1a, 0x1a2a4a, 0x404040},
	"Material Dark": {0x121212, 0x1e1e1e, 0x333333, 0xffffff, 0x2e2e2e, 0x1e1e1e, 0x2e2e2e, 0x121212, 0x3a1010, 0x103a10, 0x10203a, 0x333333},
	"Light Style":   {0xffffff, 0xffffff, 0xe0e0e0, 0x000000, 0xf5f5f5, 0xffffff, 0xf0f0f0, 0xffffff, 0xe0b0b0, 0xb0d0b0, 0xb0c0d8, 0xe0e0e0},
	"Ayu Mirage":    {0x1f2430, 0x232834, 0x191e2a, 0xcbccc6, 0x2a2f3a, 0x232834, 0x2a2f3a, 0x1f2430, 0x3a1f1f, 0x1f3a1f, 0x1f2a3a, 0x191e2a},
	"Dracula":       {0x282a36, 0x343746, 0x21222c, 0xf8f8f2, 0x44475a, 0x343746, 0x44475a, 0x282a36, 0x44282a, 0x283844, 0x2a2844, 0x21222c},
}

var roles = map[uint32]int{
	0x111111: 0, 0x151515: 0, 0x181818: 0, 0x1a1a1a: 0, 0x1c1c1c: 0, 0x1e1e1e: 0,
	0x1e1e1f: 1, 0x222222: 1, 0x252525: 1, 0x2a2a2a: 1, 0x2b2b2b: 1, 0x2d2d2d: 1,
	0x0a0a0a: 2, 0x404040: 6, 0x444444: 6,
	0xc0c0c0: 3, 0xc8c8cc: 3, 0xcccccc: 3, 0xd0d0d0: 3, 0xdddddd: 3, 0xe0e0e0: 3,
	0x303030: 4, 0x333333: 4, 0x353535: 4, 0x383838: 4, 0x3a3a3a: 4, 0x3a3a3e: 4, 0x3d3d3d: 4, 0x555555: 4,
	0x666666: 5, 0x888888: 5, 0x999999: 5, 0x9a9a9e: 5, 0xaaaaaa: 5,
}

var remap map[uint32]color.NRGBA

// Map translates a stock chrome color to its equivalent in the active color scheme.
func Map(c color.NRGBA) color.NRGBA {
	if m, ok := remap[uint32(c.R)<<16|uint32(c.G)<<8|uint32(c.B)]; ok {
		m.A = c.A
		return m
	}
	return c
}

// Scheme returns the palette for a color scheme name and makes it the active remap target.
func Scheme(name string) *Palette {
	s, ok := schemes[name]
	if !ok {
		remap = nil
		return &Default
	}
	solid := func(v uint32) color.NRGBA {
		if _, stock := roles[v]; stock {
			v ^= 1
		}
		return rgb(v)
	}
	bg, panel, border, text, hover := solid(s.bg), solid(s.panel), solid(s.border), solid(s.text), solid(s.hover)
	button, buttonHover, input := solid(s.button), solid(s.buttonHover), solid(s.input)
	dim, faint := solid(rgbValue(Mix(text, panel, 0.3))), solid(rgbValue(Mix(text, panel, 0.5)))
	p := Default
	p.Name = name
	p.WindowBg, p.PanelDark, p.TabActiveBg, p.DialogTitle, p.ScrollTrack, p.TooltipBg = bg, bg, bg, bg, bg, bg
	p.TitleBar, p.Panel, p.DialogBg, p.MenuBg, p.SliderThumb = panel, panel, panel, panel, panel
	p.Border, p.BorderLight, p.TitleBorder, p.TooltipBorder, p.InputBorder, p.MenuBorder, p.SliderTrack, p.ScrollThumb = border, border, border, border, border, border, border, border
	p.TitleText, p.ChromeText, p.Text, p.TabActiveText, p.TooltipText, p.InputText, p.CheckboxMark, p.MenuText = text, text, text, text, text, text, text, text
	p.ChromeHover, p.BorderHover, p.TabHoverBg, p.MenuHover = hover, hover, hover, hover
	p.PanelHeader, p.PanelRaised, p.InputBg = button, buttonHover, input
	p.TextDim, p.TextFaint, p.TabText, p.Placeholder = dim, faint, dim, faint
	p.AccentDark = rgb(0x4a9eff)
	p.FrameBg, p.FrameSelected, p.FrameMulti, p.Divider = solid(s.frame), solid(s.selected), solid(s.multi), solid(s.divider)
	p.RulerBg, p.RulerTick, p.RulerText, p.SpriteBg, p.SpriteSelected = border, text, text, bg, rgb(0x4a9eff)
	if int(s.bg>>16) > 0x80 {
		p.TextOn, p.ScrollThumb = text, hover
	}
	bevel(&p)
	retarget(bg, panel, p.Border, text, hover, dim, p.BorderLight)
	return &p
}

func retarget(targets ...color.NRGBA) {
	remap = map[uint32]color.NRGBA{}
	for v, role := range roles {
		remap[v] = targets[role]
	}
}

// bevel gives a themed palette's controls a lit top-left edge and a shaded bottom-right edge, keeping every result clear of the remapped stock colors.
func bevel(p *Palette) {
	solid := func(c color.NRGBA) color.NRGBA {
		if _, stock := roles[rgbValue(c)]; stock {
			c.B ^= 1
		}
		return c
	}
	white, black, shade := rgb(0xffffff), rgb(0), float32(0.6)
	if p.PanelHeader.G > 0x80 {
		p.PanelHeader, shade = solid(Mix(p.PanelHeader, black, 0.06)), 0.35
	}
	p.BorderLight, p.Border = solid(Mix(p.PanelHeader, white, 0.2)), solid(Mix(p.PanelHeader, black, shade))
	if p.Accent == p.AccentDark {
		p.Accent = solid(Mix(p.AccentDark, white, 0.35))
	}
}

func rgbValue(c color.NRGBA) uint32 { return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B) }
