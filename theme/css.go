package theme

import (
	"image/color"
	"regexp"
	"strconv"
	"strings"
)

var cssCommentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)

var cssRuleRe = regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`)

var cssColorRe = regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|rgba?\([^)]*\)|\b(?:black|white)\b`)

// CSSValues returns a stylesheet's declarations keyed by "selector|property", and its variables by name.
func CSSValues(css string) map[string]string {
	out := map[string]string{}
	for _, rule := range cssRuleRe.FindAllStringSubmatch(cssCommentRe.ReplaceAllString(css, ""), -1) {
		for _, declaration := range strings.Split(rule[2], ";") {
			property, value, ok := strings.Cut(declaration, ":")
			if !ok {
				continue
			}
			property, value = strings.TrimSpace(property), strings.TrimSpace(strings.Replace(value, "!important", "", 1))
			if strings.HasPrefix(property, "--") {
				out[property] = value
				continue
			}
			for _, selector := range strings.Split(rule[1], ",") {
				out[strings.TrimSpace(selector)+"|"+property] = value
			}
		}
	}
	return out
}

// CSSColor reads the first colour of a CSS value.
func CSSColor(value string) (color.NRGBA, bool) {
	found := cssColorRe.FindString(value)
	switch {
	case found == "black":
		return color.NRGBA{A: 255}, true
	case found == "white":
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255}, true
	case strings.HasPrefix(found, "#"):
		digits := found[1:]
		if len(digits) == 3 || len(digits) == 4 {
			wide := ""
			for _, d := range digits {
				wide += string(d) + string(d)
			}
			digits = wide
		}
		if len(digits) == 6 {
			digits += "ff"
		}
		v, err := strconv.ParseUint(digits, 16, 32)
		return color.NRGBA{R: uint8(v >> 24), G: uint8(v >> 16), B: uint8(v >> 8), A: uint8(v)}, err == nil && len(digits) == 8
	case found != "":
		parts := strings.FieldsFunc(found[strings.Index(found, "(")+1:len(found)-1], func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
		if len(parts) < 3 {
			return color.NRGBA{}, false
		}
		channel := [4]float64{0, 0, 0, 1}
		for i := range min(4, len(parts)) {
			v, err := strconv.ParseFloat(parts[i], 64)
			if err != nil {
				return color.NRGBA{}, false
			}
			channel[i] = v
		}
		clamp := func(v float64) uint8 { return uint8(max(0, min(255, v))) }
		return color.NRGBA{R: clamp(channel[0]), G: clamp(channel[1]), B: clamp(channel[2]), A: clamp(channel[3] * 255)}, true
	}
	return color.NRGBA{}, false
}

// CSS lays a custom stylesheet's colours over a palette and makes them the active remap target.
func CSS(base *Palette, css string) *Palette {
	values, p, applied := CSSValues(css), *base, false
	set := func(keys []string, fields ...*color.NRGBA) {
		for _, key := range keys {
			value, ok := values[key]
			if !ok && strings.HasSuffix(key, "|background") {
				value, ok = values[key+"-color"]
			}
			if c, valid := CSSColor(value); ok && valid {
				for _, field := range fields {
					*field = c
				}
				applied = true
				return
			}
		}
	}
	keys := func(k ...string) []string { return k }
	set(keys("body|background"), &p.WindowBg, &p.PanelDark)
	set(keys("body|color"), &p.Text, &p.TitleText, &p.ChromeText, &p.TabActiveText, &p.MenuText, &p.InputText, &p.CheckboxMark)
	set(keys("#wailsBar|background"), &p.TitleBar)
	set(keys("#wailsBar .tb-title|color"), &p.TitleText)
	set(keys("#wailsBar button:not(.tb-winbtn)|color", "#wailsBar .tb-winbtn|color"), &p.ChromeText)
	set(keys("#wailsBar button:not(.tb-winbtn):hover|background", "#wailsBar .tb-winbtn:hover|background"), &p.ChromeHover)
	set(keys("#wailsBar .tb-close:hover|background"), &p.CloseHover)
	set(keys("#wailsBar|border-bottom"), &p.TitleBorder)
	set(keys(".left-panel|background", ".right-panel|background", ".toolbar|background"), &p.Panel, &p.MenuBg)
	set(keys(".left-panel|border-color", ".tabs|border-bottom"), &p.Border, &p.BorderLight, &p.MenuBorder, &p.SliderTrack, &p.ScrollThumb)
	set(keys(".toolbar button|background", ".right-panel button|background"), &p.PanelHeader, &p.PanelRaised)
	set(keys(".toolbar button:hover|background", ".right-panel button:hover|background"), &p.MenuHover, &p.BorderHover)
	set(keys(".toolbar button.active|background", ".canvas-controls button.active|background"), &p.Accent, &p.AccentDark)
	set(keys(".tabs|background"), &p.PanelDark, &p.ScrollTrack)
	set(keys(".tab|color"), &p.TabText)
	set(keys(".tab.active|background"), &p.TabActiveBg)
	set(keys(".tab.active|color"), &p.TabActiveText)
	set(keys(".tab:hover|background"), &p.TabHoverBg)
	set(keys(".left-panel label|color", ".sprite-settings label|color"), &p.TextDim, &p.TextFaint, &p.Placeholder)
	set(keys(".left-panel textarea|background", "--dialog-input-bg"), &p.InputBg)
	set(keys("input[type=range]::-webkit-slider-thumb|background"), &p.SliderThumb)
	set(keys("--dialog-bg"), &p.DialogBg, &p.DialogTitle)
	set(keys("--dialog-border"), &p.InputBorder)
	set(keys("--canvas-bg", ".canvas-container|background"), &p.CanvasVoid)
	set(keys("--canvas-grid"), &p.CanvasGrid)
	set(keys("--preview-bg", ".sprite-preview|background"), &p.SpriteBg)
	set(keys("--sprite-preview-selection"), &p.SpriteSelected)
	set(keys("--timeline-frame-bg"), &p.FrameBg)
	set(keys("--timeline-frame-selected-bg"), &p.FrameSelected)
	set(keys("--timeline-frame-multi-bg"), &p.FrameMulti)
	set(keys("--quadrant-divider"), &p.Divider)
	set(keys("--timeline-ruler-bg"), &p.RulerBg)
	set(keys("--timeline-ruler-tick"), &p.RulerTick)
	set(keys("--timeline-ruler-text"), &p.RulerText)
	set(keys("--tooltip-bg"), &p.TooltipBg)
	set(keys("--tooltip-color"), &p.TooltipText)
	set(keys("--tooltip-border"), &p.TooltipBorder)
	if !applied {
		return base
	}
	p.Name = base.Name
	targets := []color.NRGBA{p.WindowBg, p.Panel, p.Border, p.Text, p.ChromeHover, p.TextDim}
	remap = map[uint32]color.NRGBA{}
	for v, role := range roles {
		remap[v] = targets[role]
	}
	return &p
}
