package app

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/theme"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type changelogEntry struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Tag     string   `json:"tag"`
	Changes []string `json:"changes"`
}

// codeSchemeNames mirror the Suite's editor color-scheme dropdown. These change
// the code-editor syntax palette, not the application chrome.
var codeSchemeNames = []string{
	"Default", "Fusion Light", "Fusion Dark", "Dark Style", "Dark Orange", "Aqua",
	"Elegant Dark", "Material Dark", "Light Style", "Ayu Mirage", "Dracula",
}

var (
	changelogOnce    sync.Once
	changelogEntries []changelogEntry
	changelogOK      bool
)

func changelogList() ([]changelogEntry, bool) {
	changelogOnce.Do(func() {
		data, err := assets.Changelog()
		if err != nil {
			return
		}
		changelogOK = json.Unmarshal(data, &changelogEntries) == nil
	})
	return changelogEntries, changelogOK
}

type changelogRow struct {
	kind    int
	y, h    float64
	text    string
	version string
	tag     string
	date    string
	bullet  bool
}

type changelogLayout struct {
	valid  bool
	width  int
	font   string
	size   unit.Sp
	rows   []changelogRow
	height float64
}

var changelogLayoutCache changelogLayout

// Changelog metrics measured from the old HTML build: a 13px header line at
// 1.6 line-height with 6px padding and a 1px rule, an 8px gap, then 12px list
// items at 19.1875px line boxes with 4px between items and 20px between
// releases. Keeping the fractional values is what makes the scroll geometry
// match the DOM.
const (
	changelogHeaderH   = 20.796875
	changelogHeaderPad = 6.0
	changelogHeaderGap = 8.0
	changelogRule      = 1.0
	changelogLineH     = 19.1875
	changelogItemGap   = 4.0
	changelogEntryGap  = 20.0
	changelogTextInset = 20
)

func changelogLayoutFor(c *ui.Context, width int) *changelogLayout {
	size := unit.Sp(12)
	if changelogLayoutCache.valid && changelogLayoutCache.width == width && changelogLayoutCache.font == c.Metrics.FontName && changelogLayoutCache.size == size {
		return &changelogLayoutCache
	}
	entries, ok := changelogList()
	if !ok {
		return nil
	}
	changelogLayoutCache = changelogLayout{valid: true, width: width, font: c.Metrics.FontName, size: size}
	headerH := changelogHeaderH + changelogHeaderPad + changelogRule
	y := 0.0
	for _, e := range entries {
		changelogLayoutCache.rows = append(changelogLayoutCache.rows, changelogRow{kind: 0, y: y, h: headerH, version: e.Version, tag: e.Tag, date: e.Date})
		y += headerH + changelogHeaderGap
		for i, ch := range e.Changes {
			lines := c.Fonts.WrapFast(c.Gtx, ch, size, c.Metrics.FontName, width)
			for j, line := range lines {
				changelogLayoutCache.rows = append(changelogLayoutCache.rows, changelogRow{kind: 1, y: y, h: changelogLineH, text: line, bullet: j == 0})
				y += changelogLineH
			}
			if i != len(e.Changes)-1 {
				y += changelogItemGap
			}
		}
		y += changelogEntryGap
	}
	changelogLayoutCache.height = y
	return &changelogLayoutCache
}

func (a *App) drawAbout(c *ui.Context, window image.Rectangle) {
	a.modalBlockOnly(c, window)
	w := c.Gtx.Metric.Dp(unit.Dp(600))
	h := c.Gtx.Metric.Dp(unit.Dp(420))
	if max := window.Dx() * 92 / 100; w > max {
		w = max
	}
	if max := window.Dy() * 80 / 100; h > max {
		h = max
	}
	r := centered(window, w, h)
	ui.MarkRect("about.box", r)
	ui.Shadow(c.Ops(), r, c.Th)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.PanelDark)
	titleH := c.Gtx.Metric.Dp(unit.Dp(40))
	title := image.Rect(r.Min.X+2, r.Min.Y+2, r.Max.X-2, r.Min.Y+2+titleH)
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	ui.DrawImage(c.Ops(), assets.Favicon(), image.Rect(title.Min.X+14, title.Min.Y+7, title.Min.X+32, title.Min.Y+25), true)
	c.Text(image.Rect(title.Min.X+40, title.Min.Y+10, title.Min.X+140, title.Min.Y+28), "GSuite", 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, ui.AlignStart)
	tabs := []string{"About", "Changelog"}
	tabWidths := []int{67, 93}
	tx := title.Max.X
	for i := len(tabs) - 1; i >= 0; i-- {
		tx -= tabWidths[i]
	}
	for i, t := range tabs {
		tr := image.Rect(tx, title.Min.Y, tx+tabWidths[i], title.Min.Y+38)
		info, reg := a.area("aboutTab:"+t).Update(c.Gtx, tr, pointer.CursorPointer)
		// The old build's global `button.active` rule keeps About blue with
		// !important even after Changelog becomes the selected tab.
		if i == 0 {
			topRoundedFill(c, tr, 4, color.NRGBA{R: 0x44, G: 0x72, B: 0xc4, A: 0xff})
		} else if a.aboutTab == i {
			topRoundedFill(c, tr, 4, color.NRGBA{R: 0x25, G: 0x25, B: 0x25, A: 0xff})
		}
		ui.Fill(c.Ops(), image.Rect(tr.Min.X, tr.Min.Y, tr.Min.X+1, tr.Max.Y), color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
		col := color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}
		if a.aboutTab == i {
			col = color.NRGBA{R: 0x4a, G: 0x9e, B: 0xff, A: 0xff}
		}
		c.TextMid(tr, t, 12, col, ui.AlignCenter)
		if info.Clicked {
			a.aboutTab = i
		}
		reg()
		tx += tabWidths[i]
	}
	content := image.Rect(r.Min.X+2, title.Max.Y, r.Max.X-2, r.Max.Y-57)
	ui.MarkRect("about.content", content)
	ui.Fill(c.Ops(), image.Rect(content.Min.X, content.Max.Y, content.Max.X, content.Max.Y+1), color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
	ui.WithClip(c.Ops(), content, func() {
		if a.aboutTab == 0 {
			a.drawAboutPage(c, content)
			return
		}
		layout := changelogLayoutFor(c, content.Dx()-50)
		if layout == nil {
			c.Text(content, "Changelog unavailable", 12, c.Th.Error, ui.AlignStart)
			return
		}
		info, reg := a.area("changelogScroll").Update(c.Gtx, content, pointer.CursorDefault)
		if info.Scroll.Y != 0 {
			a.aboutScroll.Offset += info.Scroll.Y
		}
		reg()
		maxScroll := int(math.Ceil(layout.height + 40 - float64(content.Dy())))
		if maxScroll < 0 {
			maxScroll = 0
		}
		a.aboutScroll.Clamp(maxScroll)
		if maxScroll > 0 {
			track := image.Rect(content.Max.X-10, content.Min.Y, content.Max.X, content.Max.Y)
			ui.MarkRect("changelog.scrollbar", track)
			a.aboutScroll.Offset = c.Scrollbar(a.bs("changelogBar"), track, a.aboutScroll.Offset, maxScroll+content.Dy(), content.Dy())
			a.aboutScroll.Clamp(maxScroll)
		}
		x0 := content.Min.X + 20
		x1 := content.Max.X - 30
		ui.MarkRect("changelog.frame", image.Rect(x0, content.Min.Y+20, x1, content.Max.Y))
		y0 := float64(content.Min.Y+20) - float64(a.aboutScroll.Offset)
		textCol := color.NRGBA{R: 0xc0, G: 0xc0, B: 0xc0, A: 0xff}
		tagColors := map[string]color.NRGBA{
			"GSuite":         {R: 0xc7, G: 0x92, B: 0xea, A: 255},
			"Level Editor":   {R: 0x4a, G: 0x9e, B: 0xff, A: 255},
			"Gani Editor":    {R: 0x56, G: 0xd3, B: 0x64, A: 255},
			"Gmap Generator": {R: 0xff, G: 0xa6, B: 0x57, A: 255},
			"Setshape2":      {R: 0xff, G: 0x7b, B: 0x72, A: 255},
		}
		for _, row := range layout.rows {
			y := y0 + row.y
			if y+row.h < float64(content.Min.Y) || y > float64(content.Max.Y) {
				continue
			}
			yi := int(math.Round(y))
			if row.kind == 0 {
				v := "v" + row.version
				c.Text(image.Rect(x0, yi+2, x1, yi+22), v, 13, color.NRGBA{R: 0x56, G: 0x9c, B: 0xd6, A: 255}, ui.AlignStart)
				vw := c.Fonts.Measure(c.Gtx, v, 13, c.Metrics.FontName, 1<<20, ui.AlignStart).X
				space := c.Fonts.Measure(c.Gtx, " ", 13, c.Metrics.FontName, 1<<20, ui.AlignStart).X
				tag := "(" + row.tag + ")"
				tagCol := color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 255}
				if tc, ok := tagColors[row.tag]; ok {
					tagCol = tc
				}
				c.Text(image.Rect(x0+vw+space, yi+4, x1, yi+22), tag, 12, tagCol, ui.AlignStart)
				tw := c.Fonts.Measure(c.Gtx, tag, 12, c.Metrics.FontName, 1<<20, ui.AlignStart).X
				c.Text(image.Rect(x0+vw+space+tw+space, yi+4, x1, yi+22), row.date, 12, color.NRGBA{R: 0x66, G: 0x66, B: 0x66, A: 255}, ui.AlignStart)
				ruleY := int(math.Round(y0 + row.y + changelogHeaderH + changelogHeaderPad))
				ui.Fill(c.Ops(), image.Rect(x0, ruleY, x1, ruleY+1), color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 0xff})
				continue
			}
			if row.bullet {
				bx := x0 + 7
				by := yi + 7
				ui.Fill(c.Ops(), image.Rect(bx+1, by, bx+2, by+1), textCol)
				ui.Fill(c.Ops(), image.Rect(bx, by+1, bx+3, by+2), textCol)
				ui.Fill(c.Ops(), image.Rect(bx+1, by+2, bx+2, by+3), textCol)
			}
			c.Text(image.Rect(x0+20, yi+2, x0+20+100000, yi+22), row.text, 12, textCol, ui.AlignStart)
		}
	})
	closeR := image.Rect(r.Max.X-84, r.Max.Y-44, r.Max.X-18, r.Max.Y-14)
	ui.MarkRect("about.close", closeR)
	if c.Button(a.bs("aboutClose"), closeR, "Close", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		a.showAbout = false
	}
}

// topRoundedFill paints a tab background with the 4px rounded top corners of
// the old CSS tabs.
func topRoundedFill(c *ui.Context, r image.Rectangle, radius int, col color.NRGBA) {
	defer clip.RRect{Rect: r, NW: radius, NE: radius}.Push(c.Ops()).Pop()
	ui.Fill(c.Ops(), r, col)
}

// drawAboutPage renders the About tab with the old 12px paragraph metrics and
// the 11px credits block.
func (a *App) drawAboutPage(c *ui.Context, content image.Rectangle) {
	x := content.Min.X + 20
	width := content.Dx() - 40
	y := float64(content.Min.Y + 20)
	textCol := color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}
	lines := func(text string) int {
		paras := c.Fonts.WrapFast(c.Gtx, text, 12, c.Metrics.FontName, width)
		for _, line := range paras {
			yi := int(math.Round(y)) + 1
			c.Text(image.Rect(x, yi, x+100000, yi+20), line, 12, textCol, ui.AlignStart)
			y += changelogLineH
		}
		return len(paras)
	}
	for i, text := range []string{"A suite of tools for Graal Online development \u2014 includes a .gani animation editor, .nw/.graal/.zelda level editor, Gmap Generator, and Setshape2 editor.", "Part of Preagonal/OpenGraal \u2014 preserving Graal for future generations."} {
		start := int(math.Round(y))
		lines(text)
		ui.MarkRect(fmt.Sprintf("about.p%d", i+1), image.Rect(x, start, content.Max.X-20, int(math.Round(y))))
		y += 12
	}
	borderY := int(math.Round(y))
	ui.MarkRect("about.rule", image.Rect(x, borderY, content.Max.X-20, borderY+1))
	ui.Fill(c.Ops(), image.Rect(x, borderY, content.Max.X-20, borderY+1), color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
	y += 13
	dim := color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}
	link := color.NRGBA{R: 0x4a, G: 0x9e, B: 0xff, A: 0xff}
	yi := int(math.Round(y)) + 3
	ui.MarkRect("about.credits", image.Rect(x, yi, x+100000, yi+18))
	c.Text(image.Rect(x, yi, x+100000, yi+18), "Credits:", 11, dim, ui.AlignStart)
	y += 17.6
	credits := []struct{ prefix, link string }{
		{"Original C++ TilesEditor by ", "Stefan Knorr"},
		{"Modern C++ TilesEditor by ", "39ster/luke graham"},
		{"Icon (+setshape2 concept) by ", "DustyPorViva"},
		{"GSuite (+setimgpart editor) by ", "denveous"},
	}
	for i, cr := range credits {
		yi := int(math.Round(y)) + 3
		ui.MarkRect(fmt.Sprintf("about.credit:%d", i), image.Rect(x, yi, x+100000, yi+18))
		c.Text(image.Rect(x, yi, x+100000, yi+18), cr.prefix, 11, dim, ui.AlignStart)
		px := c.Fonts.Measure(c.Gtx, cr.prefix, 11, c.Metrics.FontName, 1<<20, ui.AlignStart).X
		c.Text(image.Rect(x+px, yi, x+100000, yi+18), cr.link, 11, link, ui.AlignStart)
		y += 17.6
	}
}

func (a *App) drawSettings(c *ui.Context, window image.Rectangle) {
	a.modalBlockOnly(c, window)
	w := c.Gtx.Metric.Dp(unit.Dp(400))
	h := c.Gtx.Metric.Dp(unit.Dp(589))
	if h > window.Dy()-24 {
		h = window.Dy() - 24
	}
	if w > window.Dx()-24 {
		w = window.Dx() - 24
	}
	r := centered(window, w, h)
	ui.MarkRect("settings.box", r)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.PanelDark)
	inner := image.Rect(r.Min.X+2, r.Min.Y+2, r.Max.X-2, r.Max.Y-2)
	title := image.Rect(inner.Min.X, inner.Min.Y, inner.Max.X, inner.Min.Y+38)
	ui.MarkRect("settings.title", title)
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	ui.DrawIcon(c.Ops(), a.icon("gear", c.Th.Text), image.Rect(title.Min.X+14, title.Min.Y+11, title.Min.X+30, title.Min.Y+27))
	c.Text(image.Rect(title.Min.X+36, title.Min.Y+10, title.Max.X-260, title.Min.Y+28), "Settings", 13, color.NRGBA{R: 0xc0, G: 0xc0, B: 0xc0, A: 0xff}, ui.AlignStart)
	tabs := []string{"General", "Canvas", "Keybinds"}
	tabW := []int{77, 77, 86}
	tx := title.Max.X
	for i := len(tabs) - 1; i >= 0; i-- {
		tx -= c.Gtx.Metric.Dp(unit.Dp(tabW[i]))
	}
	for i, t := range tabs {
		tr := image.Rect(tx, title.Min.Y, tx+c.Gtx.Metric.Dp(unit.Dp(tabW[i])), title.Min.Y+36)
		ui.MarkRect("settings.tab:"+t, tr)
		info, reg := a.area("settingsTab:"+t).Update(c.Gtx, tr, pointer.CursorPointer)
		if a.settingsTab == i {
			topRoundedFill(c, tr, 4, color.NRGBA{R: 0x44, G: 0x72, B: 0xc4, A: 0xff})
		}
		c.TextMid(tr, t, 12, c.Th.Text, ui.AlignCenter)
		if info.Clicked {
			a.settingsTab = i
			a.settingsKBScroll.Offset = 0
			a.settingsGeneralScroll.Offset = 0
		}
		reg()
		tx += c.Gtx.Metric.Dp(unit.Dp(tabW[i]))
	}
	footerTop := inner.Max.Y - c.Gtx.Metric.Dp(unit.Dp(89))
	panel := image.Rect(inner.Min.X+20, title.Max.Y, inner.Max.X-20, footerTop)
	ui.MarkRect("settings.panel", panel)
	if a.settingsTab == 0 {
		a.settingsGeneral(c, panel)
	} else if a.settingsTab == 1 {
		a.settingsCanvas(c, panel)
	} else {
		a.settingsKeybinds(c, image.Rect(panel.Min.X, panel.Min.Y+16, panel.Max.X-18, panel.Max.Y))
	}
	ui.MarkRect("settings.footer", image.Rect(inner.Min.X, footerTop, inner.Max.X, inner.Max.Y))
	ui.Fill(c.Ops(), image.Rect(inner.Min.X, footerTop, inner.Max.X, footerTop+1), c.Th.PanelDark)
	fx0 := inner.Min.X + 20
	fx1 := inner.Max.X - 20
	colW := (fx1 - fx0 - 8) / 2
	settingsButton := func(id string, rect image.Rectangle, label string, bg, fg color.NRGBA) bool {
		info, reg := a.area(id).Update(c.Gtx, rect, pointer.CursorPointer)
		ui.MarkRect(id, rect)
		fill := bg
		if info.Hover {
			fill = theme.Mix(bg, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, 0.08)
		}
		ui.Fill(c.Ops(), rect, fill)
		ui.Stroke(c.Ops(), rect, 1, c.Th.PanelDark)
		c.TextMid(rect, label, 12, fg, ui.AlignCenter)
		reg()
		return info.Clicked
	}
	row1 := footerTop + c.Gtx.Metric.Dp(unit.Dp(17))
	row2 := row1 + c.Gtx.Metric.Dp(unit.Dp(28))
	btn := color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff}
	if settingsButton("settingsDefaults", image.Rect(fx0, row1, fx0+colW, row1+24), "Defaults", btn, c.Th.Text) {
		a.applyDefaultSettings()
	}
	reset := image.Rect(fx0+colW+8, row1, fx1, row1+24)
	if settingsButton("settingsReset", reset, "", btn, c.Th.Text) {
		a.confirmMsg = "Reset the editor to default state? This will reset zoom, pan, selections, UI layout, and all settings."
		a.confirmClear = true
		a.confirmClearChecked = false
		a.confirmYes = func() {
			a.applyDefaultSettings()
			a.settingsGeneralScroll.Offset = 0
			a.settingsKBScroll.Offset = 0
			a.showSettings = false
			a.status = "Editor reset to defaults"
		}
		a.showConfirm = true
	}
	mid := reset.Min.Add(reset.Size().Div(2))
	ui.DrawIcon(c.Ops(), a.icon("recycle", c.Th.Text), image.Rect(mid.X-7, mid.Y-7, mid.X+7, mid.Y+7))
	if settingsButton("settingsCancel", image.Rect(fx0, row2, fx0+colW, row2+24), "Cancel", btn, c.Th.Text) {
		a.showSettings = false
	}
	if settingsButton("settingsOK", image.Rect(fx0+colW+8, row2, fx1, row2+24), "OK", color.NRGBA{R: 0x44, G: 0x72, B: 0xc4, A: 0xff}, c.Th.TextOn) {
		a.applySettings()
		a.showSettings = false
	}
}

func (a *App) settingsSlider(id string) *ui.SliderState {
	if a.settingSliders == nil {
		a.settingSliders = map[string]*ui.SliderState{}
	}
	st := a.settingSliders[id]
	if st == nil {
		st = &ui.SliderState{}
		a.settingSliders[id] = st
	}
	return st
}

func (a *App) settingsGeneral(c *ui.Context, panel image.Rectangle) {
	ui.MarkRect("settings.panel.general", panel)
	content := image.Rect(panel.Min.X, panel.Min.Y+16, panel.Max.X-18, panel.Max.Y)
	info, reg := a.area("settingsGeneral").Update(c.Gtx, panel, pointer.CursorDefault)
	reg()
	if info.Scroll.Y != 0 {
		a.settingsGeneralScroll.Offset += info.Scroll.Y
	}
	a.settingsGeneralScroll.Clamp(a.settingsGeneralMax)
	start := content.Min.Y - a.settingsGeneralScroll.Offset
	x, right := content.Min.X, content.Max.X
	label := func(y int, text string) {
		c.Text(image.Rect(x, y, right, y+18), text, 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, ui.AlignStart)
	}
	fontNames := []string{"Arial", "chevyray", "chevyrayOeuf", "Comic Sans MS", "Courier New", "Georgia", "Helvetica", "Impact", "Press Start 2P", "Silkscreen", "Tahoma", "Tempus Sans ITC", "Times New Roman", "Trebuchet MS", "Verdana"}
	fontIdx := 0
	for i, f := range fontNames {
		if strings.EqualFold(f, a.uiFont) {
			fontIdx = i
		}
	}
	fontStyles := []string{"Normal", "Italic", "Bold", "Bold Italic"}
	fontSizes := []string{"8px", "10px", "12px", "14px", "16px", "18px", "20px"}
	sizeIdx := clamp(a.uiFontSize/2-4, 0, len(fontSizes)-1)
	y := start
	ui.WithClip(c.Ops(), panel, func() {
		label(y, "Font:")
		a.dropdownButton(c, "settingsFont", image.Rect(x, y+26, right, y+56), fontNames[fontIdx], fontNames, fontIdx, func(i int) { a.uiFont = fontNames[i] })
		a.metrics.FontName = uiFontAlias(a.uiFont)
		y += 72
		label(y, "Font Size:")
		a.dropdownButton(c, "settingsFontSize", image.Rect(x, y+26, right, y+56), fontSizes[sizeIdx], fontSizes, sizeIdx, func(i int) { a.uiFontSize = 8 + i*2 })
		if a.uiFontSize >= 8 {
			a.metrics.BodySize = unit.Sp(a.uiFontSize)
			a.metrics.SmallSize = unit.Sp(max(8, a.uiFontSize-1))
		}
		y += 72
		label(y, "Font Style:")
		a.dropdownButton(c, "settingsFontStyle", image.Rect(x, y+26, right, y+56), fontStyles[a.uiFontStyle%len(fontStyles)], fontStyles, a.uiFontStyle%len(fontStyles), func(i int) {
			a.uiFontStyle = i
			a.metrics.FontStyle = i
		})
		y += 72
		label(y, fmt.Sprintf("UI Scale: %d%%", a.uiScale))
		scale := c.Slider(a.settingsSlider("uiScale"), image.Rect(x, y+26, right, y+34), float64(a.uiScale), 50, 200)
		a.uiScale = int(math.Round(scale))
		numR := image.Rect(x, y+48, right, y+74)
		if v, _ := c.Input(a.input("settingsUIScaleNumber"), numR, strconv.Itoa(a.uiScale), ""); v != strconv.Itoa(a.uiScale) {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				a.uiScale = clamp(n, 50, 200)
			}
		}
		y += 90
		ui.Fill(c.Ops(), image.Rect(x, y, right, y+1), color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
		label(y+16, "Options:")
		y += 48
		checkRow := func(id string, yy int, text string, v *bool) {
			box := image.Rect(x, yy, x+16, yy+16)
			ui.MarkRect("settings.check:"+id, box)
			if *v {
				ui.Fill(c.Ops(), box, color.NRGBA{R: 0x4a, G: 0x9e, B: 0xff, A: 0xff})
				ui.CheckMark(c.Ops(), box, iconWhite)
			} else {
				ui.Fill(c.Ops(), box, c.Th.InputBg)
				ui.Stroke(c.Ops(), box, 1, c.Th.BorderHover)
			}
			c.Text(image.Rect(x+24, yy-1, right, yy+17), text, 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, ui.AlignStart)
			bi, breg := a.area(id).Update(c.Gtx, image.Rect(x, yy, right, yy+18), pointer.CursorPointer)
			breg()
			if bi.Clicked {
				*v = !*v
			}
		}
		for _, o := range []struct {
			id, label string
			v         *bool
		}{
			{"settingsSwapKeys", "Swap WASD/Arrow Keys", &a.swapKeys},
			{"settingsPixelRendering", "Pixel Perfect Rendering", &a.pixelPerfect},
			{"settingsAutoSave", "Auto Save", &a.autosave},
			{"settingsShowGrid", "Show Grid", &a.showGrid},
			{"settingsShowGaniGuides", "Show Gani Guides", &a.ganiGuides},
			{"settingsGifAnimations", "GIF Animations", &a.gifAnimations},
			{"settingsLightEffects", "Light Effects", &a.lightEffects},
			{"settingsShowPlaceholders", "Show Placeholders", &a.showPlaceholders},
			{"settingsTimelinePreviews", "Timeline Frame Previews", &a.timelinePreviews},
		} {
			checkRow(o.id, y, o.label, o.v)
			y += 26
		}
		if runtime.GOOS != "js" {
			ink := color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}
			ui.Fill(c.Ops(), image.Rect(content.Min.X, y+8, content.Max.X, y+9), color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
			c.Text(image.Rect(content.Min.X, y+25, content.Max.X, y+43), "System:", 12, ink, ui.AlignStart)
			br := image.Rect(content.Min.X, y+49, min(content.Max.X, content.Min.X+230), y+75)
			if c.Button(a.bs("settingsRegisterAssoc"), br, "Register File Associations", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
				a.assocStatus, a.assocFailed = "Registering...", false
				a.referenceAsync(func() func() {
					message, err := registerFileAssociations()
					return func() {
						if a.assocStatus, a.assocFailed = message, err != nil; err != nil {
							a.assocStatus = err.Error()
						}
					}
				})
			}
			status := color.NRGBA{R: 0x66, G: 0xcc, B: 0x66, A: 0xff}
			if a.assocFailed {
				status = color.NRGBA{R: 0xff, G: 0x66, B: 0x66, A: 0xff}
			}
			c.Text(image.Rect(content.Min.X, y+81, content.Max.X, y+120), a.assocStatus, 11, status, ui.AlignStart)
			y += 112
		}
	})
	used := y + a.settingsGeneralScroll.Offset - panel.Min.Y
	a.settingsGeneralMax = max(0, used-panel.Dy())
	a.scrollBar(c, "settingsGeneralBar", panel, &a.settingsGeneralScroll.Offset, used)
}

// scrollBar keeps a panel offset inside its content and draws a draggable scrollbar when the content overflows.
func (a *App) scrollBar(c *ui.Context, id string, area image.Rectangle, offset *int, content int) {
	limit := max(0, content-area.Dy())
	if *offset = clamp(*offset, 0, limit); limit == 0 {
		return
	}
	track := image.Rect(area.Max.X-c.Gtx.Metric.Dp(unit.Dp(7)), area.Min.Y, area.Max.X, area.Max.Y)
	ui.MarkRect(id, track)
	if next := clamp(c.Scrollbar(a.bs(id), track, *offset, content, area.Dy()), 0, limit); next != *offset {
		*offset = next
		c.Gtx.Execute(op.InvalidateCmd{})
	}
}

func (a *App) settingsCanvas(c *ui.Context, panel image.Rectangle) {
	ui.MarkRect("settings.panel.canvas", panel)
	content := image.Rect(panel.Min.X, panel.Min.Y+16, panel.Max.X-18, panel.Max.Y)
	x, right := content.Min.X, content.Max.X
	ui.WithClip(c.Ops(), panel, func() {
		c.Text(image.Rect(x, content.Min.Y, right, content.Min.Y+18), "Selection Border:", 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, ui.AlignStart)
		y := content.Min.Y + 30
		c.Text(image.Rect(x, y, right, y+18), "Color:", 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, ui.AlignStart)
		well := image.Rect(x, y+26, right, y+58)
		a.drawColorWell(c, well, a.selBorderColor)
		ui.MarkRect("settings.selColor", well)
		hexR := image.Rect(x, y+64, right, y+90)
		hex := fmt.Sprintf("#%02x%02x%02x", a.selBorderColor.R, a.selBorderColor.G, a.selBorderColor.B)
		if v, _ := c.Input(a.input("settingsSelColor"), hexR, hex, ""); v != hex {
			if col, ok := parseHexColor(strings.TrimSpace(v)); ok {
				a.selBorderColor = col
			}
		}
		y += 106
		c.Text(image.Rect(x, y, right, y+18), "Thickness:", 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, ui.AlignStart)
		th := c.Slider(a.settingsSlider("selBorderWidth"), image.Rect(x, y+26, right, y+34), float64(a.selBorderWidth), 1, 10)
		a.selBorderWidth = clamp(int(math.Round(th)), 1, 10)
		if v, _ := c.Input(a.input("settingsSelWidth"), image.Rect(x, y+48, right, y+74), strconv.Itoa(a.selBorderWidth), ""); v != strconv.Itoa(a.selBorderWidth) {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				a.selBorderWidth = clamp(n, 1, 10)
			}
		}
		y += 90
		c.Text(image.Rect(x, y, right, y+18), fmt.Sprintf("Opacity: %d%%", a.selBorderOpacity), 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, ui.AlignStart)
		op := c.Slider(a.settingsSlider("selBorderOpacity"), image.Rect(x, y+26, right, y+34), float64(a.selBorderOpacity), 0, 100)
		a.selBorderOpacity = clamp(int(math.Round(op)), 0, 100)
	})
}

func uiFontAlias(name string) string {
	switch name {
	case "chevyrayOeuf":
		return "chevyrayOeuf"
	case "Press Start 2P":
		return "PressStart2P"
	case "Silkscreen":
		return "Silkscreen"
	case "Tempus Sans ITC":
		return "TempusSansITC"
	case "Monospace":
		return "monospace"
	case "chevyray":
		return "chevyray"
	default:
		return "chevyray"
	}
}

func (a *App) drawColorWell(c *ui.Context, r image.Rectangle, col color.NRGBA) {
	ui.Fill(c.Ops(), r, c.Th.InputBg)
	ui.Stroke(c.Ops(), r, 1, c.Th.BorderHover)
	inner := image.Rect(r.Min.X+1, r.Min.Y+1, r.Max.X-1, r.Max.Y-1)
	ui.Fill(c.Ops(), inner, col)
	ui.Stroke(c.Ops(), inner, 1, c.Th.Border)
}

func (a *App) assignKeybind(action, binding string) {
	if name, ok := strings.CutPrefix(action, "level:"); ok {
		if a.levelKeys == nil {
			a.levelKeys = map[string]string{}
		}
		a.levelKeys[name], a.status = binding, name+" = "+fmtBinding(binding)
	}
	for i := range a.keybinds {
		if a.keybinds[i].action == action {
			a.keybinds[i].key = binding
			a.status = action + " = " + binding
		}
	}
	a.keybindCapture = ""
	a.saveSettings()
}

func (a *App) resetKeybind(action string) {
	if name, ok := strings.CutPrefix(action, "level:"); ok {
		delete(a.levelKeys, name)
		a.status = "Reset " + name
	}
	for i := range a.keybinds {
		if a.keybinds[i].action == action {
			a.keybinds[i].key = a.keybinds[i].def
			a.status = "Reset " + action
		}
	}
	a.keybindCapture = ""
	a.saveSettings()
}

// shownKeybinds lists the gani shortcuts in the gani editor and the level shortcuts elsewhere.
func (a *App) shownKeybinds() []keybindRow {
	if an, _, _ := a.activeGani(); an != nil {
		return a.keybinds
	}
	rows := make([]keybindRow, len(levelKeyDefs))
	for i, d := range levelKeyDefs {
		rows[i] = keybindRow{label: d.label, action: d.label, section: true}
		if d.action != "" {
			rows[i] = keybindRow{label: d.label, action: "level:" + d.action, key: fmtBinding(a.levelBinding(d.action))}
		}
	}
	return rows
}

func (a *App) settingsKeybinds(c *ui.Context, content image.Rectangle) {
	total := 26
	firstSection := true
	binds := a.shownKeybinds()
	for _, kb := range binds {
		if kb.section {
			if !firstSection {
				total += 6
			}
			total += 23
			firstSection = false
		} else {
			total += 23
		}
	}
	maxScroll := total - content.Dy()
	if maxScroll < 0 {
		maxScroll = 0
	}
	info, reg := a.area("settingsKB").Update(c.Gtx, content, pointer.CursorDefault)
	reg()
	if info.Scroll.Y != 0 {
		a.settingsKBScroll.Offset += info.Scroll.Y
	}
	a.settingsKBScroll.Clamp(maxScroll)
	area := clip.Rect(content).Push(c.Ops())
	top := content.Min.Y - a.settingsKBScroll.Offset
	c.Text(image.Rect(content.Min.X, top, content.Min.X+108, top+18), "Editable Shortcuts", 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, ui.AlignStart)
	ui.MarkRect("settings.kb.header", image.Rect(content.Min.X, top, content.Max.X, top+18))
	c.Text(image.Rect(content.Min.X+112, top, content.Max.X, top+18), "click to rebind   \u00b7   right-click to reset", 10, color.NRGBA{R: 0x66, G: 0x66, B: 0x66, A: 0xff}, ui.AlignStart)
	y := top + 26
	first := true
	row := 0
	for _, kb := range binds {
		if kb.label == "" {
			kb.label = kb.action
		}
		if kb.section {
			if !first {
				y += 6
			}
			c.Text(image.Rect(content.Min.X+16, y, content.Max.X, y+17), strings.ToUpper(kb.action), 11, color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, ui.AlignStart)
			y += 23
			first = false
			continue
		}
		c.TextMid(image.Rect(content.Min.X+16, y, content.Max.X-82, y+18), kb.label, 12, color.NRGBA{R: 0xc0, G: 0xc0, B: 0xc0, A: 0xff}, ui.AlignStart)
		br := image.Rect(content.Max.X-72, y, content.Max.X, y+18)
		ui.MarkRect(fmt.Sprintf("settings.kb:%d", row), br)
		row++
		binfo, breg := a.area("kb:"+kb.action).Update(c.Gtx, br, pointer.CursorPointer)
		ui.Fill(c.Ops(), br, c.Th.InputBg)
		ui.Stroke(c.Ops(), br, 1, color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 0xff})
		keyLabel := kb.key
		if a.keybindCapture == kb.action {
			keyLabel = "..."
			ui.Stroke(c.Ops(), br, 1, c.Th.Accent)
		}
		c.TextMid(br, keyLabel, 11, c.Th.Text, ui.AlignCenter)
		breg()
		if binfo.Clicked {
			a.keybindCapture = kb.action
			a.status = "Press a key for " + kb.label
		}
		if binfo.RightClick {
			a.resetKeybind(kb.action)
		}
		y += 23
	}
	area.Pop()
	a.scrollBar(c, "settingsKBBar", image.Rect(content.Min.X, content.Min.Y, content.Max.X+14, content.Max.Y), &a.settingsKBScroll.Offset, total)
}

func (a *App) drawNewFile(c *ui.Context, window image.Rectangle) {
	r := centered(window, 223, 242)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff})
	c.Text(image.Rect(r.Min.X+30, r.Min.Y+26, r.Max.X-30, r.Min.Y+46), "New File", 13, c.Th.Text, ui.AlignStart)
	items := []struct {
		id, label, format string
	}{
		{"newNW", ".nw \u2014 Graal Level (text)", "nw"},
		{"newGraal", ".graal \u2014 Classic Binary", "graal"},
		{"newZelda", ".zelda \u2014 Zelda Binary", "zelda"},
		{"newGani", ".gani \u2014 Graal Animation", "gani"},
	}
	y := r.Min.Y + 49
	for _, it := range items {
		br := image.Rect(r.Min.X+30, y, r.Min.X+193, y+26)
		if c.Button(a.bs(it.id), br, it.label, ui.ButtonOptions{Kind: ui.ButtonSmall, AlignLeft: true, PadX: 5}) {
			a.showNewFile = false
			if it.format == "gani" {
				ng := gani.New()
				gv := newGaniView()
				gv.selected = 0
				a.openDocument(&Doc{Kind: KindGani, Title: fmt.Sprintf("New %d.gani", a.newCounter), Gani: ng, GV: gv})
				a.newCounter++
			} else {
				n := level.New()
				n.Level.SourceFormat = it.format
				n.Zoom = 2
				n.CenterPending = true
				a.addLevelTab(n)
				ext := "." + it.format
				if it.format == "nw" {
					ext = ".nw"
				}
				a.docs[a.active].Title = fmt.Sprintf("new %d%s", a.newCounter, ext)
				a.newCounter++
			}
		}
		y += 34
	}
	if c.Button(a.bs("newCancel"), image.Rect(r.Min.X+130, r.Min.Y+192, r.Min.X+193, r.Min.Y+218), "Cancel", ui.ButtonOptions{Kind: ui.ButtonSmall}) {
		a.showNewFile = false
	}
}

func (a *App) drawOpenDefault(c *ui.Context, window image.Rectangle) {
	a.modalBackdrop(c, window)
	dir := "levels"
	if a.defaultTab == 0 {
		dir = "ganis"
	}
	files := assets.ListFiles(dir)
	var valid []string
	for _, f := range files {
		name := filepath.Base(f)
		ext := strings.ToLower(filepath.Ext(name))
		if a.defaultTab == 0 {
			if ext == ".gani" {
				valid = append(valid, f)
			}
		} else {
			switch ext {
			case ".nw", ".graal", ".zelda", ".gmap":
				valid = append(valid, f)
			}
		}
	}
	contentH := len(valid) * 43
	if contentH < 300 {
		contentH = 300
	}
	if contentH > 420 {
		contentH = 420
	}
	r := centered(window, 420, contentH+91)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.PanelDark)
	title := image.Rect(r.Min.X+2, r.Min.Y+2, r.Max.X-2, r.Min.Y+42)
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	ui.DrawIcon(c.Ops(), a.icon("book", iconWhite), image.Rect(title.Min.X+14, title.Min.Y+9, title.Min.X+30, title.Min.Y+25))
	c.Text(image.Rect(title.Min.X+38, title.Min.Y+9, title.Max.X-150, title.Min.Y+27), "Open Default", c.Metrics.BodySize, color.NRGBA{R: 0xc0, G: 0xc0, B: 0xc0, A: 0xff}, ui.AlignStart)
	tabNames := []string{"Ganis", "Levels"}
	tabWidths := []int{65, 73}
	tx := title.Max.X
	for i := len(tabNames) - 1; i >= 0; i-- {
		tx -= tabWidths[i]
	}
	for i, name := range tabNames {
		tr := image.Rect(tx, title.Min.Y, tx+tabWidths[i], title.Min.Y+38)
		info, reg := a.area("defaultTab:"+name).Update(c.Gtx, tr, pointer.CursorPointer)
		if a.defaultTab == i {
			ui.Fill(c.Ops(), tr, color.NRGBA{R: 0x44, G: 0x72, B: 0xc4, A: 0xff})
		} else if info.Hover {
			ui.Fill(c.Ops(), tr, c.Th.TabHoverBg)
		}
		col := c.Th.TextDim
		if a.defaultTab == i {
			col = c.Th.TextOn
		}
		c.TextMid(tr, name, c.Metrics.BodySize, col, ui.AlignCenter)
		if info.Clicked {
			a.defaultTab = i
		}
		reg()
		tx += tabWidths[i]
	}
	content := image.Rect(r.Min.X+2, r.Min.Y+42, r.Max.X-2, r.Max.Y-49)
	ui.Fill(c.Ops(), content, c.Th.Panel)
	maxScroll := len(valid)*43 - content.Dy()
	a.debugMax = maxScroll
	a.defaultMax = maxScroll
	a.defaultArea = content
	if maxScroll < 0 {
		maxScroll = 0
	}
	info, reg := a.area("defaultList").Update(c.Gtx, content, pointer.CursorDefault)
	reg()
	if info.Scroll.Y != 0 {
		a.defaultScroll.Offset += info.Scroll.Y
	}
	a.defaultScroll.Clamp(maxScroll)
	hoverRow := -1
	if info.Hover {
		if idx := (info.Position.Y + a.defaultScroll.Offset) / 43; idx >= 0 && idx < len(valid) {
			hoverRow = idx
		}
	}
	y := content.Min.Y - a.defaultScroll.Offset
	ui.WithClip(c.Ops(), content, func() {
		for i, f := range valid {
			name := filepath.Base(f)
			item := image.Rect(content.Min.X, y, content.Max.X, y+43)
			if i == hoverRow {
				ui.Fill(c.Ops(), item, c.Th.PanelRaised)
			}
			ui.Fill(c.Ops(), image.Rect(item.Min.X, item.Max.Y-1, item.Max.X, item.Max.Y), c.Th.PanelDark)
			c.Text(image.Rect(item.Min.X+16, item.Min.Y+12, item.Max.X-16, item.Min.Y+30), name, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
			y += 43
		}
	})
	if info.Clicked {
		if idx := (info.Position.Y + a.defaultScroll.Offset) / 43; idx >= 0 && idx < len(valid) {
			f := valid[idx]
			name := filepath.Base(f)
			if data, err := assets.Read(f); err == nil {
				if a.defaultTab == 0 {
					if err := a.openGani(name, data, ""); err == nil {
						a.showDefaults = false
					}
				} else if ed, err := level.LoadData(data, name); err == nil {
					ed.Zoom = 2
					ed.CenterPending = true
					a.addLevelTab(ed)
					a.showDefaults = false
				}
			}
		}
	}
	a.scrollBar(c, "defaultListBar", content, &a.defaultScroll.Offset, len(valid)*43)
	if c.Button(a.bs("defaultOpenCancel"), image.Rect(r.Max.X-88, r.Max.Y-31, r.Max.X-16, r.Max.Y-5), "Cancel", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		a.showDefaults = false
	}
}

func (a *App) drawOpenDialog(c *ui.Context, window image.Rectangle) {
	a.modalBackdrop(c, window)
	w := c.Gtx.Metric.Dp(unit.Dp(460))
	h := window.Dy() * 8 / 10
	r := centered(window, w, h)
	ui.Shadow(c.Ops(), r, c.Th)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.Border)
	titleH := c.Gtx.Metric.Dp(unit.Dp(40))
	title := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+titleH)
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	ui.Fill(c.Ops(), image.Rect(title.Min.X, title.Max.Y-2, title.Max.X, title.Max.Y), c.Th.Border)
	ui.DrawIcon(c.Ops(), assets.IconTinted("book", 32, c.Th.Text), image.Rect(title.Min.X+12, title.Min.Y+11, title.Min.X+31, title.Min.Y+30))
	c.Text(image.Rect(title.Min.X+40, title.Min.Y, title.Max.X-40, title.Max.Y), "Open File", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	if c.Button(a.bs("openX"), image.Rect(r.Max.X-40, title.Min.Y, r.Max.X, title.Max.Y), "", ui.ButtonOptions{Kind: ui.ButtonTitleBar, Icon: a.icon("times", c.Th.TextDim), IconSize: 12}) {
		a.showOpen = false
	}
	tabs := []string{"Ganis", "Levels"}
	tx := title.Max.X - 240
	for i, t := range tabs {
		tr := image.Rect(tx, title.Min.Y, tx+110, title.Max.Y)
		info, reg := a.area("openTab:"+t).Update(c.Gtx, tr, pointer.CursorPointer)
		if a.openTab == i {
			ui.Fill(c.Ops(), tr, c.Th.Panel)
			ui.Fill(c.Ops(), image.Rect(tr.Min.X, tr.Max.Y-2, tr.Max.X, tr.Max.Y), c.Th.Accent)
		} else if info.Hover {
			ui.Fill(c.Ops(), tr, c.Th.TabHoverBg)
		}
		col := c.Th.TextDim
		if a.openTab == i {
			col = c.Th.Accent
		}
		c.TextMid(tr, t, c.Metrics.BodySize, col, ui.AlignCenter)
		if info.Clicked {
			a.openTab = i
		}
		reg()
		tx += 112
	}
	list := image.Rect(r.Min.X+8, title.Max.Y+8, r.Max.X-8, r.Max.Y-100)
	ui.Fill(c.Ops(), list, c.Th.PanelHeader)
	files := a.defaultFiles(a.openTab)
	info, reg := a.area("openList").Update(c.Gtx, list, pointer.CursorDefault)
	reg()
	if info.Scroll.Y != 0 {
		a.openScroll.Offset += info.Scroll.Y
	}
	rowH := c.Gtx.Metric.Dp(unit.Dp(30))
	maxRows := list.Dy() / max(1, rowH)
	a.openArea = list
	a.openMax = max(0, (len(files)-maxRows)*rowH)
	a.openScroll.Clamp(a.openMax)
	start := a.openScroll.Offset / max(1, rowH)
	if start > len(files)-1 {
		start = max(0, len(files)-1)
	}
	if start < 0 {
		start = 0
	}
	hoverRow := -1
	if info.Hover {
		if idx := (info.Position.Y - 2) / max(1, rowH); idx >= 0 && idx < maxRows {
			hoverRow = idx
			if start+hoverRow >= len(files) {
				hoverRow = -1
			}
		}
	}
	for i := 0; i < maxRows && start+i < len(files); i++ {
		idx := start + i
		row := image.Rect(list.Min.X+2, list.Min.Y+2+i*rowH, list.Max.X-2, list.Min.Y+2+(i+1)*rowH)
		if a.openSelected == idx {
			ui.Fill(c.Ops(), row, c.Th.AccentDark)
		} else if i == hoverRow {
			ui.Fill(c.Ops(), row, c.Th.PanelRaised)
		}
		c.Text(image.Rect(row.Min.X+10, row.Min.Y, row.Max.X-10, row.Max.Y), files[idx].name, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	}
	if info.Clicked {
		if idx := (info.Position.Y - 2) / max(1, rowH); idx >= 0 && idx < maxRows {
			if start+idx < len(files) {
				a.openSelected = start + idx
			}
		}
	}
	if a.openMax > 0 {
		a.scrollBar(c, "openListBar", list, &a.openScroll.Offset, a.openMax+list.Dy())
	}
	footer := image.Rect(r.Min.X, r.Max.Y-88, r.Max.X, r.Max.Y)
	ui.Fill(c.Ops(), footer, c.Th.DialogTitle)
	ui.Fill(c.Ops(), image.Rect(footer.Min.X, footer.Min.Y, footer.Max.X, footer.Min.Y+1), c.Th.Border)
	pathR := image.Rect(footer.Min.X+10, footer.Min.Y+8, footer.Max.X-10, footer.Min.Y+34)
	path := ""
	if a.openSelected >= 0 && a.openSelected < len(files) {
		path = files[a.openSelected].path
	}
	if path == "" {
		path = "Select a file above or type a path"
	}
	c.Text(pathR, path, c.Metrics.SmallSize, c.Th.TextDim, ui.AlignStart)
	bw := c.Gtx.Metric.Dp(unit.Dp(100))
	fy := footer.Min.Y + 44
	if c.Button(a.bs("openCancel"), image.Rect(footer.Max.X-bw*2-24, fy, footer.Max.X-bw-32, fy+30), "Cancel", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		a.showOpen = false
	}
	if c.Button(a.bs("openConfirm"), image.Rect(footer.Max.X-bw-16, fy, footer.Max.X-16, fy+30), "Open", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		if a.openSelected >= 0 && a.openSelected < len(files) {
			a.openChosen(files[a.openSelected])
		}
	}
}

type fileChoice struct {
	name string
	path string
	disk bool
	data func() ([]byte, error)
}

func (a *App) defaultFiles(tab int) []fileChoice {
	var out []fileChoice
	if tab == 0 {
		for _, f := range assets.ListFiles("ganis") {
			if !strings.HasSuffix(strings.ToLower(f), ".gani") {
				continue
			}
			name := filepath.Base(f)
			out = append(out, fileChoice{name: name, path: f, data: func() ([]byte, error) { return assets.Read(f) }})
		}
		out = append(out, a.loadWorkspaceGanis(CurrentPath())...)
		return out
	}
	for _, f := range assets.ListFiles("levels") {
		ext := strings.ToLower(filepath.Ext(f))
		if ext != ".nw" && ext != ".graal" && ext != ".zelda" && ext != ".gmap" {
			continue
		}
		name := filepath.Base(f)
		out = append(out, fileChoice{name: name, path: f, data: func() ([]byte, error) { return assets.Read(f) }})
	}
	out = append(out, a.loadWorkspaceLevels(CurrentPath())...)
	return out
}

func (a *App) openChosen(f fileChoice) {
	if a.openTab == 0 {
		data, err := f.data()
		if err != nil {
			a.status = "Open failed: " + err.Error()
			return
		}
		if err := a.openGani(f.name, data, map[bool]string{true: f.path, false: ""}[f.disk]); err != nil {
			a.status = "Open failed: " + err.Error()
			return
		}
		a.status = "Opened " + f.name
		a.showOpen = false
		return
	}
	var ed *level.Editor
	var err error
	if f.disk {
		ed, err = level.Open(f.path)
	} else {
		var data []byte
		data, err = f.data()
		if err == nil {
			ed, err = level.LoadData(data, f.name)
			if err == nil {
				ed.Path = ""
			}
		}
	}
	if err != nil {
		a.status = "Open failed: " + err.Error()
		return
	}
	ed.Name = f.name
	ed.CenterView(900, 620)
	a.addLevelTab(ed)
	a.showOpen = false
}

func (a *App) drawSaveAs(c *ui.Context, window image.Rectangle) {
	a.modalBlockOnly(c, window)
	w := c.Gtx.Metric.Dp(unit.Dp(440))
	h := c.Gtx.Metric.Dp(unit.Dp(180))
	r := centered(window, w, h)
	ui.Shadow(c.Ops(), r, c.Th)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.Border)
	title := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+36)
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	c.Text(image.Rect(title.Min.X+12, title.Min.Y, title.Max.X-12, title.Max.Y), "Save As", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	nameR := image.Rect(r.Min.X+16, title.Max.Y+18, r.Max.X-16, title.Max.Y+50)
	initial := ""
	extDefault := ".nw"
	if ed := a.activeLevel(); ed != nil {
		initial = filepath.Base(ed.Name)
		if initial == "" {
			initial = "untitled.nw"
		}
	} else if an, _, d := a.activeGani(); an != nil && d != nil {
		initial = filepath.Base(d.Title)
		if initial == "" || initial == "*untitled.gani" {
			initial = "untitled.gani"
		}
		extDefault = ".gani"
	}
	name := a.input("saveName")
	txt, _ := c.Input(name, nameR, initial, "file name")
	if c.Button(a.bs("saveCancel"), image.Rect(r.Max.X-216, r.Max.Y-42, r.Max.X-116, r.Max.Y-12), "Cancel", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		a.showSaveAs = false
	}
	if c.Button(a.bs("saveOK"), image.Rect(r.Max.X-106, r.Max.Y-42, r.Max.X-16, r.Max.Y-12), "Save", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		txt = strings.TrimSpace(txt)
		if txt == "" {
			txt = "untitled" + extDefault
		}
		if filepath.Ext(txt) == "" {
			txt += extDefault
		}
		path := txt
		if !filepath.IsAbs(path) {
			path = filepath.Join(CurrentPath(), path)
		}
		if ed := a.activeLevel(); ed != nil {
			if _, err := ed.SaveAs(path); err != nil {
				a.status = "Save failed: " + err.Error()
			} else {
				a.status = "Saved " + filepath.Base(path)
				a.syncDocTitles()
				a.showSaveAs = false
			}
		} else if an, _, d := a.activeGani(); an != nil && d != nil {
			d.GaniPath = path
			d.GaniDirty = true
			if _, err := a.saveGaniDoc(d); err != nil {
				a.status = "Save failed: " + err.Error()
			} else {
				a.status = "Saved " + filepath.Base(path)
				a.showSaveAs = false
			}
		}
	}
}

func (a *App) drawConfirm(c *ui.Context, window image.Rectangle) {
	a.modalBackdrop(c, window)
	h := 172
	if a.confirmClear {
		h = 190
	}
	r := centered(window, 400, h)
	ui.MarkRect("confirm.box", r)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.Border)
	title := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+38)
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	ui.DrawIcon(c.Ops(), a.icon("exclamation-circle", c.Th.Text), image.Rect(title.Min.X+16, title.Min.Y+9, title.Min.X+32, title.Min.Y+25))
	c.Text(image.Rect(title.Min.X+40, title.Min.Y+10, title.Max.X-12, title.Min.Y+28), "Confirm", 13, c.Th.Text, ui.AlignStart)
	msg := image.Rect(r.Min.X+22, r.Min.Y+54, r.Max.X-22, r.Max.Y)
	ui.MarkRect("confirm.message", image.Rect(msg.Min.X, msg.Min.Y, msg.Max.X, msg.Min.Y+38))
	lines := c.Fonts.WrapFast(c.Gtx, a.confirmMsg, 12, c.Metrics.FontName, msg.Dx())
	for i, line := range lines {
		if i > 2 {
			break
		}
		c.Text(image.Rect(msg.Min.X, msg.Min.Y+int(float64(i)*changelogLineH), msg.Max.X, msg.Min.Y+int(float64(i+1)*changelogLineH)), line, 12, c.Th.Text, ui.AlignStart)
	}
	if a.confirmClear {
		label := "Also clear all localStorage data"
		tw := c.Fonts.Measure(c.Gtx, label, 12, c.Metrics.FontName, 1<<20, ui.AlignStart).X
		gx := r.Min.X + (r.Dx()-(16+8+tw))/2
		box := image.Rect(gx, r.Min.Y+109, gx+16, r.Min.Y+125)
		ui.MarkRect("confirm.clearBox", box)
		if a.confirmClearChecked {
			ui.Fill(c.Ops(), box, color.NRGBA{R: 0x4a, G: 0x9e, B: 0xff, A: 0xff})
			ui.CheckMark(c.Ops(), box, iconWhite)
		} else {
			ui.Fill(c.Ops(), box, c.Th.InputBg)
			ui.Stroke(c.Ops(), box, 1, c.Th.BorderHover)
		}
		c.Text(image.Rect(gx+24, r.Min.Y+109, r.Max.X-22, r.Min.Y+127), label, 12, c.Th.Text, ui.AlignStart)
		ci, creg := a.area("confirmClear").Update(c.Gtx, image.Rect(gx, r.Min.Y+108, gx+24+tw, r.Min.Y+127), pointer.CursorPointer)
		creg()
		if ci.Clicked {
			a.confirmClearChecked = !a.confirmClearChecked
		}
	}
	by := r.Min.Y + 142
	yesR := image.Rect(r.Min.X+138, by, r.Min.X+198, by+26)
	noR := image.Rect(r.Min.X+208, by, r.Min.X+261, by+26)
	ui.MarkRect("confirm.yes", yesR)
	ui.MarkRect("confirm.no", noR)
	if c.Button(a.bs("confirmNo"), noR, "No", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		a.showConfirm = false
		a.confirmYes = nil
		a.confirmClear = false
	}
	if c.Button(a.bs("confirmYes"), yesR, "Yes", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		if a.confirmClear && a.confirmClearChecked {
			a.clearPersistentSettings()
		}
		fn := a.confirmYes
		a.showConfirm = false
		a.confirmYes = nil
		a.confirmClear = false
		if fn != nil {
			fn()
		}
	}
}

func (a *App) drawGaniDefaultDialog(c *ui.Context, window image.Rectangle) {
	a.modalBackdrop(c, window)
	w := c.Gtx.Metric.Dp(unit.Dp(420))
	h := c.Gtx.Metric.Dp(unit.Dp(190))
	r := image.Rect(window.Min.X+(window.Dx()-w)/2, window.Min.Y+(window.Dy()-h)/2, window.Min.X+(window.Dx()-w)/2+w, window.Min.Y+(window.Dy()-h)/2+h)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.Border)
	title := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+34)
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	c.Text(image.Rect(title.Min.X+12, title.Min.Y, title.Max.X-12, title.Max.Y), "Animation Defaults", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	y := title.Max.Y + 16
	c.Text(image.Rect(r.Min.X+16, y, r.Min.X+100, y+20), "Key:", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	keyR := image.Rect(r.Min.X+104, y, r.Max.X-16, y+24)
	ui.Sunken(c.Ops(), keyR, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
	var key string
	if a.gdNew {
		key, _ = c.Input(&a.gdKey, image.Rect(keyR.Min.X+4, keyR.Min.Y, keyR.Max.X-4, keyR.Max.Y), "SPRITES", "")
	} else {
		key = a.gdKey.Editor.Text()
		c.Text(image.Rect(keyR.Min.X+6, keyR.Min.Y, keyR.Max.X-6, keyR.Max.Y), key, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	}
	y += 32
	c.Text(image.Rect(r.Min.X+16, y, r.Min.X+100, y+20), "Value:", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	val, _ := c.Input(&a.gdValue, image.Rect(r.Min.X+104, y, r.Max.X-16, y+24), "sprites.png", "")
	bw := c.Gtx.Metric.Dp(unit.Dp(88))
	if c.Button(a.bs("gdCancel"), image.Rect(r.Max.X-16-bw, r.Max.Y-40, r.Max.X-16, r.Max.Y-12), "Cancel", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		a.showGaniDefault = false
	}
	if c.Button(a.bs("gdSave"), image.Rect(r.Max.X-32-2*bw, r.Max.Y-40, r.Max.X-32-bw, r.Max.Y-12), "Save", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		an, _, doc := a.activeGani()
		key = strings.ToUpper(strings.TrimSpace(key))
		if an != nil && key != "" {
			if _, exists := an.Defaults[key]; !exists {
				an.DefaultOrder = append(an.DefaultOrder, key)
			}
			an.Defaults[key] = strings.TrimSpace(val)
			a.markGaniDirty(doc)
		}
		a.showGaniDefault = false
	}
}

func (a *App) drawGaniImport(c *ui.Context, window image.Rectangle) {
	a.modalBackdrop(c, window)
	w := c.Gtx.Metric.Dp(unit.Dp(480))
	h := min(c.Gtx.Metric.Dp(unit.Dp(520)), window.Dy()-40)
	r := image.Rect(window.Min.X+(window.Dx()-w)/2, window.Min.Y+(window.Dy()-h)/2, window.Min.X+(window.Dx()-w)/2+w, window.Min.Y+(window.Dy()-h)/2+h)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.Border)
	title := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+34)
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	c.Text(image.Rect(title.Min.X+12, title.Min.Y, title.Max.X-12, title.Max.Y), "Import Sprites from Gani", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	list := image.Rect(r.Min.X+8, title.Max.Y+8, r.Max.X-8, r.Max.Y-46)
	ui.Fill(c.Ops(), list, c.Th.PanelDark)
	ui.Stroke(c.Ops(), list, 1, c.Th.Border)
	names := []string{}
	for _, f := range assets.ListFiles("ganis") {
		if strings.HasSuffix(strings.ToLower(f), ".gani") {
			names = append(names, filepath.Base(f))
		}
	}
	rowH := c.Gtx.Metric.Dp(unit.Dp(24))
	maxScroll := len(names)*rowH - list.Dy()
	if maxScroll < 0 {
		maxScroll = 0
	}
	info, reg := a.area("ganiImportList").Update(c.Gtx, list, pointer.CursorDefault)
	reg()
	if info.Scroll.Y != 0 {
		a.ganiImportScroll.Offset += info.Scroll.Y
	}
	a.ganiImportScroll.Clamp(maxScroll)
	y := list.Min.Y - a.ganiImportScroll.Offset
	area := clip.Rect(list).Push(c.Ops())
	for _, name := range names {
		rr := image.Rect(list.Min.X, y, list.Max.X, y+rowH)
		if rr.Max.Y > list.Min.Y && rr.Min.Y < list.Max.Y {
			c.Text(image.Rect(rr.Min.X+8, rr.Min.Y, rr.Max.X-8, rr.Max.Y), name, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
			ri, rreg := a.area("ganiImport:"+name).Update(c.Gtx, rr, pointer.CursorPointer)
			rreg()
			if ri.Clicked {
				a.importGaniSprites(name)
				return
			}
		}
		y += rowH
	}
	area.Pop()
	a.scrollBar(c, "ganiImportBar", list, &a.ganiImportScroll.Offset, len(names)*rowH)
	if c.Button(a.bs("ganiImportCancel"), image.Rect(r.Max.X-16-90, r.Max.Y-38, r.Max.X-16, r.Max.Y-10), "Cancel", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		a.showGaniImport = false
	}
}

func (a *App) importGaniSprites(name string) {
	an, gv, doc := a.activeGani()
	if an == nil || gv == nil {
		a.showGaniImport = false
		return
	}
	data, err := assets.Read("ganis/" + name)
	if err != nil {
		a.status = "Import failed: " + err.Error()
		return
	}
	src, err := gani.Parse(data)
	if err != nil {
		a.status = "Import failed: " + err.Error()
		return
	}
	a.ganiSnapshot(an, gv)
	next := 0
	for _, idx := range an.Order {
		if idx >= next {
			next = idx + 1
		}
	}
	remap := map[int]int{}
	for _, oldIdx := range src.Order {
		sp := src.Sprites[oldIdx]
		if sp == nil {
			continue
		}
		remap[oldIdx] = next
		next++
	}
	for _, oldIdx := range src.Order {
		sp := src.Sprites[oldIdx]
		if sp == nil {
			continue
		}
		cp := *sp
		cp.Index = remap[oldIdx]
		cp.Attached = nil
		for _, at := range sp.Attached {
			if ni, ok := remap[at.Index]; ok {
				cp.Attached = append(cp.Attached, gani.Attach{Index: ni, Offset: at.Offset})
			}
		}
		an.Sprites[cp.Index] = &cp
		an.Order = append(an.Order, cp.Index)
	}
	if len(src.Order) > 0 {
		gv.selected = remap[src.Order[0]]
	}
	if gv.selected < 0 {
		gv.selected = firstSprite(an)
	}
	gv.scrollToSel = true
	gv.inputs = map[string]*ui.InputState{}
	a.markGaniDirty(doc)
	a.status = "Imported " + name
	a.showGaniImport = false
}

func (a *App) drawGaniImages(c *ui.Context, window image.Rectangle) {
	a.modalBackdrop(c, window)
	w := c.Gtx.Metric.Dp(unit.Dp(620))
	h := min(c.Gtx.Metric.Dp(unit.Dp(540)), window.Dy()-40)
	r := image.Rect(window.Min.X+(window.Dx()-w)/2, window.Min.Y+(window.Dy()-h)/2, window.Min.X+(window.Dx()-w)/2+w, window.Min.Y+(window.Dy()-h)/2+h)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.Border)
	title := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+34)
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	c.Text(image.Rect(title.Min.X+12, title.Min.Y, title.Max.X-12, title.Max.Y), "Workspace Images", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	list := image.Rect(r.Min.X+8, title.Max.Y+8, r.Max.X-8, r.Max.Y-46)
	ui.Fill(c.Ops(), list, c.Th.PanelDark)
	ui.Stroke(c.Ops(), list, 1, c.Th.Border)
	var names []string
	for _, f := range assets.ListFiles("images") {
		ext := strings.ToLower(filepath.Ext(f))
		if ext == ".png" || ext == ".gif" || ext == ".bmp" || ext == ".jpg" || ext == ".jpeg" {
			names = append(names, filepath.Base(f))
		}
	}
	cellW := c.Gtx.Metric.Dp(unit.Dp(118))
	cellH := c.Gtx.Metric.Dp(unit.Dp(96))
	cols := max(1, list.Dx()/cellW)
	rows := (len(names) + cols - 1) / cols
	maxScroll := rows*cellH - list.Dy()
	if maxScroll < 0 {
		maxScroll = 0
	}
	info, reg := a.area("ganiImageList").Update(c.Gtx, list, pointer.CursorDefault)
	reg()
	if info.Scroll.Y != 0 {
		a.ganiImageScroll.Offset += info.Scroll.Y
	}
	a.ganiImageScroll.Clamp(maxScroll)
	area := clip.Rect(list).Push(c.Ops())
	for i, name := range names {
		col, row := i%cols, i/cols
		cr := image.Rect(list.Min.X+col*cellW+4, list.Min.Y+row*cellH+4-a.ganiImageScroll.Offset,
			list.Min.X+col*cellW+cellW-4, list.Min.Y+row*cellH+cellH-4-a.ganiImageScroll.Offset)
		if cr.Max.Y < list.Min.Y || cr.Min.Y > list.Max.Y {
			continue
		}
		ui.Fill(c.Ops(), cr, c.Th.PanelHeader)
		ui.Stroke(c.Ops(), cr, 1, c.Th.Border)
		if img, err := assets.Image("images/" + name); err == nil && img != nil {
			b := img.Bounds()
			scale := math.Min(float64(62)/float64(max(1, b.Dx())), float64(62)/float64(max(1, b.Dy())))
			dw, dh := int(float64(b.Dx())*scale), int(float64(b.Dy())*scale)
			dx := cr.Min.X + (cr.Dx()-dw)/2
			dy := cr.Min.Y + 4 + (62-dh)/2
			ui.DrawImage(c.Ops(), img, image.Rect(dx, dy, dx+dw, dy+dh), true)
		}
		c.Text(image.Rect(cr.Min.X+2, cr.Max.Y-18, cr.Max.X-2, cr.Max.Y-2), ellipsis(name, 16), 9, c.Th.Text, ui.AlignCenter)
		ci, creg := a.area("ganiImage:"+name).Update(c.Gtx, cr, pointer.CursorPointer)
		creg()
		if ci.Clicked {
			if an, gv, _ := a.activeGani(); an != nil && gv != nil {
				a.ganiSpriteDialogOpen(an, gv, false)
				gv.spriteSource = 0
				img := a.ganiSpriteDialogInput(gv, "image")
				img.SetText(name)
			}
			a.showGaniImages = false
			return
		}
	}
	area.Pop()
	a.scrollBar(c, "ganiImageBar", list, &a.ganiImageScroll.Offset, rows*cellH)
	if c.Button(a.bs("ganiImagesCancel"), image.Rect(r.Max.X-16-90, r.Max.Y-38, r.Max.X-16, r.Max.Y-10), "Cancel", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		a.showGaniImages = false
	}
}

func (a *App) closeModals() {
	a.showAbout = false
	a.showSettings = false
	a.showOpen = false
	a.showDefaults = false
	a.showNewFile = false
	a.showSaveAs = false
	a.showObject = false
	a.npcModal = nil
	a.showPlayer = false
	a.showConfirm = false
	a.showParticleExp = false
	a.showGaniDefault = false
	a.showGaniImport = false
	a.showGaniImages = false
	a.showGaniExport = false
	a.shot.open = false
	a.closeMCP()
	a.dropdownID = ""
	a.menu = ""
}

func (a *App) modalBackdrop(c *ui.Context, window image.Rectangle) {
	ui.Fill(c.Ops(), window, c.Th.Overlay)

}

func (a *App) modalBlockOnly(c *ui.Context, window image.Rectangle) {
	info, reg := a.area("modalBlock").Update(c.Gtx, window, pointer.CursorDefault)
	reg()
	_ = info
}

func centered(window image.Rectangle, w, h int) image.Rectangle {
	if h > window.Dy()-20 {
		h = window.Dy() - 20
	}
	if w > window.Dx()-20 {
		w = window.Dx() - 20
	}
	x := window.Min.X + (window.Dx()-w)/2
	y := window.Min.Y + (window.Dy()-h)/2
	return image.Rect(x, y, x+w, y+h)
}

func (a *App) drawMenu(c *ui.Context, window image.Rectangle) {
	// A transparent full-window catcher closes the menu.
	if a.menu != a.menuSeen {
		a.menuSeen = a.menu
		a.menuFrame = a.frameNo
		a.dropdownID = ""
	}
	if a.menuFrame != a.frameNo && a.outsideClick(c, window, a.menuRect, "menuCatcher", a.menuTrig) {
		a.menu = ""
		return
	}
	var items []ui.MenuItem
	switch a.menu {
	case "theme":
		for _, name := range codeSchemeNames {
			items = append(items, ui.MenuItem{Label: name, Enabled: true, Checked: a.codeScheme == name})
		}
		items = append(items, ui.MenuItem{Separator: true})
		items = append(items, ui.MenuItem{Label: "Custom CSS...", Enabled: true, Accent: true})
	case "functions":
		items = []ui.MenuItem{
			{Label: "Delete Edge Links", Enabled: true},
			{Label: "Trim Script Endings", Enabled: true},
			{Label: "Trim Sign Endings", Enabled: true},
		}
	case "selectFilter":
		items = []ui.MenuItem{
			{Label: "NPCs", Enabled: true, Checked: a.filterNPCs, Checkbox: true},
			{Label: "Links", Enabled: true, Checked: a.filterLinks, Checkbox: true},
			{Label: "Signs", Enabled: true, Checked: a.filterSigns, Checkbox: true},
		}
	case "visibility":
		items = []ui.MenuItem{
			{Label: "NPCs", Enabled: true, Checked: a.visNPCs, Checkbox: true},
			{Label: "Characters", Enabled: true, Checked: a.visChars, Checkbox: true},
			{Label: "Links", Enabled: true, Checked: a.visLinks, Checkbox: true},
			{Label: "Signs", Enabled: true, Checked: a.visSigns, Checkbox: true},
			{Separator: true},
			{Label: "Layer 0", Enabled: true, Checked: a.visLayer0, Checkbox: true},
			{Label: "Layer 1", Enabled: true, Checked: a.visLayer1, Checkbox: true},
			{Label: "Layer 2", Enabled: true, Checked: a.visLayer2, Checkbox: true},
		}
	case "exportAnim":
		items = []ui.MenuItem{
			{Label: "GIF animation", Enabled: true},
			{Label: "MP4 video", Enabled: true},
			{Label: "WebM video", Enabled: true},
		}
	case "ganiDefaults":
		if an, _, _ := a.activeGani(); an != nil {
			for _, key := range an.DefaultOrder {
				items = append(items, ui.MenuItem{Label: key + ": " + an.Defaults[key], Enabled: true})
			}
			items = append(items, ui.MenuItem{Separator: true})
			items = append(items, ui.MenuItem{Label: "Add Default...", Enabled: true})
		}
	}
	kind := ui.MenuTool
	if a.menu == "theme" {
		kind = ui.MenuScheme
	}
	idx := c.DrawMenu(a.bs("popupMenu"), a.menuRect, items, kind)
	if idx < 0 {
		return
	}
	switch a.menu {
	case "theme":
		if idx < len(codeSchemeNames) {
			a.setCodeScheme(codeSchemeNames[idx])
			a.saveSettings()
			a.status = "Color scheme: " + a.codeScheme
		} else {
			a.openCSSDialog()
			return
		}
		a.menu = ""
	case "functions":
		a.menu = ""
		a.runFunction(idx)
	case "ganiDefaults":
		an, _, _ := a.activeGani()
		if an != nil {
			if idx < len(an.DefaultOrder) {
				a.gdNew = false
				a.gdKey = ui.InputState{}
				a.gdValue = ui.InputState{}
				a.gdKey.SetText(an.DefaultOrder[idx])
				a.gdValue.SetText(an.Defaults[an.DefaultOrder[idx]])
				a.showGaniDefault = true
			} else {
				a.gdNew = true
				a.gdKey = ui.InputState{}
				a.gdValue = ui.InputState{}
				a.gdKey.SetText("")
				a.gdValue.SetText("sprites.png")
				a.showGaniDefault = true
			}
		}
		a.menu = ""
	case "exportAnim":
		an, gv, d := a.activeGani()
		if an != nil && d != nil {
			name := strings.TrimSuffix(filepath.Base(d.Title), filepath.Ext(d.Title))
			name = strings.TrimPrefix(name, "*")
			if name == "" {
				name = "animation"
			}
			format := []string{"gif", "mp4", "webm"}[idx]
			path := filepath.Join(CurrentPath(), name+"."+format)
			var err error
			if format == "gif" {
				if runtime.GOOS == "js" {
					var gifData []byte
					gifData, err = gani.EncodeGIF(an, 2)
					if err == nil {
						downloadFile(name+".gif", gifData)
					}
				} else {
					var gifData []byte
					gifData, err = gani.EncodeGIF(an, 2)
					if err == nil {
						a.saveBytesNative(name+".gif", gifData)
					}
				}
			} else if format == "webm" && runtime.GOOS == "js" {
				if a.exportGaniWebM(an, gv, name) {
					a.status = "Encoding WebM..."
					a.menu = ""
					return
				}
				err = errWebMUnavailable
			} else {
				err = gani.ExportVideo(an, path, format)
			}
			if err != nil {
				a.status = "Export failed: " + err.Error()
			} else {
				a.status = "Exported " + filepath.Base(path)
			}
		}
		a.menu = ""
	case "selectFilter":
		switch idx {
		case 0:
			a.filterNPCs = !a.filterNPCs
		case 1:
			a.filterLinks = !a.filterLinks
		case 2:
			a.filterSigns = !a.filterSigns
		}
	case "visibility":
		switch idx {
		case 0:
			a.visNPCs = !a.visNPCs
		case 1:
			a.visChars = !a.visChars
		case 2:
			a.visLinks = !a.visLinks
		case 3:
			a.visSigns = !a.visSigns
		case 5:
			a.visLayer0 = !a.visLayer0
		case 6:
			a.visLayer1 = !a.visLayer1
		case 7:
			a.visLayer2 = !a.visLayer2
		}
		if ed := a.activeLevel(); ed != nil {
			ed.Visible[0], ed.Visible[1], ed.Visible[2] = a.visLayer0, a.visLayer1, a.visLayer2
			ed.ShowNPCs, ed.ShowLinks, ed.ShowSigns = a.visNPCs, a.visLinks, a.visSigns
			ed.Touch()
		}
	}
}

func (a *App) runFunction(idx int) {
	ed := a.activeLevel()
	if ed == nil {
		return
	}
	switch idx {
	case 0:
		ed.Snapshot()
		count := len(ed.Level.Objects)
		ed.Level.Objects = slices.DeleteFunc(ed.Level.Objects, func(o levelfmt.Object) bool {
			return o.Type == levelfmt.ObjLink && (o.X <= 0 || o.Y <= 0 || o.X >= float64(ed.Level.Width-1) || o.Y >= float64(ed.Level.Height-1))
		})
		ed.Dirty = true
		ed.Touch()
		a.status = fmt.Sprintf("Removed %d edge links", count-len(ed.Level.Objects))
	case 1:
		ed.Snapshot()
		for i := range ed.Level.Objects {
			ed.Level.Objects[i].Code = strings.TrimRight(ed.Level.Objects[i].Code, " \t\r\n")
		}
		ed.Dirty = true
		ed.Touch()
		a.status = "Trimmed script endings"
	case 2:
		ed.Snapshot()
		for i := range ed.Level.Objects {
			if ed.Level.Objects[i].Type == levelfmt.ObjSign {
				ed.Level.Objects[i].Text = strings.TrimRight(ed.Level.Objects[i].Text, " \t\r\n")
			}
		}
		ed.Dirty = true
		ed.Touch()
		a.status = "Trimmed sign endings"
	}
}

type graalObject struct{}

func (a *App) setTheme(name string) {
	a.theme = theme.Scheme(name)
	a.themeName = a.theme.Name
	if a.customCSS != "" {
		a.theme = theme.CSS(a.theme, a.customCSS)
	}
	switch name {
	case "Fusion Light", "Light Style":
		iconWhite = color.NRGBA{A: 0xff}
	case "Dark Orange", "Aqua":
		iconWhite = a.theme.Text
	default:
		iconWhite = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	}
}

func (a *App) applyDefaultSettings() {
	a.chatFontSize = 20
	a.nickFontSize = 20
	a.uiFont = "chevyray"
	a.uiFontStyle = 0
	a.uiFontSize = 12
	a.uiScale = 100
	a.playFlowers = true
	a.objectPickup = true
	a.tileTranslucency = 0
	a.zoomSpeed = 5
	a.showGrid = false
	a.snapGrid = true
	a.autosave = false
	a.fadeLayers = true
	a.showMinimap = true
	a.selBorderColor = color.NRGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff}
	a.selBorderWidth = 2
	a.selBorderOpacity = 100
	a.swapKeys = false
	a.pixelPerfect = true
	a.ganiGuides = true
	a.gifAnimations = true
	a.lightEffects = true
	a.showPlaceholders = true
	a.timelinePreviews = true
}

type keybindRow struct {
	label   string
	action  string
	key     string
	def     string
	section bool
}

func (a *App) initDefaults() {
	a.applyDefaultSettings()
	a.keybinds = []keybindRow{
		{action: "Save", key: "Ctrl+s", def: "Ctrl+s"},
		{action: "Open", key: "Ctrl+o", def: "Ctrl+o"},
		{action: "Undo", key: "Ctrl+z", def: "Ctrl+z"},
		{action: "Redo", key: "Ctrl+y", def: "Ctrl+y"},
		{action: "Play / Pause", key: "Space", def: "Space"},
		{action: "Zoom In", key: "+", def: "+"},
		{action: "Zoom Out", key: "-", def: "-"},
		{action: "Deselect / Close", key: "Esc", def: "Esc"},
		{action: "Delete Piece", key: "Del", def: "Del"},
		{action: "Select All Sprites", key: "Ctrl+a", def: "Ctrl+a"},
		{action: "Cycle Sprite (Shift = add)", key: "Tab", def: "Tab"},
		{action: "Layer Up", key: "]", def: "]"},
		{action: "Layer Down", key: "[", def: "["},
		{action: "Previous Frame", key: ",", def: ","},
		{action: "Next Frame", key: ".", def: "."},
		{action: "Toggle Panels", key: "Alt+z", def: "Alt+z"},
		{action: "Reset Editor", key: "Ctrl+r", def: "Ctrl+r"},
		{action: "About / Info", key: "F1", def: "F1"},
		{action: "Settings", key: "F2", def: "F2"},
	}
	a.filterNPCs, a.filterLinks, a.filterSigns = true, true, true
	a.visNPCs, a.visChars, a.visLinks, a.visSigns = true, true, true, true
	a.visLayer0, a.visLayer1, a.visLayer2 = true, true, true
}

func (a *App) loadWorkspaceLevels(dir string) []fileChoice {
	var out []fileChoice
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext != ".nw" && ext != ".graal" && ext != ".zelda" && ext != ".gmap" {
			continue
		}
		p := filepath.Join(dir, e.Name())
		out = append(out, fileChoice{name: e.Name(), path: p, disk: true, data: func() ([]byte, error) { return os.ReadFile(p) }})
	}
	return out
}

func (a *App) loadWorkspaceGanis(dir string) []fileChoice {
	var out []fileChoice
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".gani") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		out = append(out, fileChoice{name: e.Name(), path: p, disk: true, data: func() ([]byte, error) { return os.ReadFile(p) }})
	}
	return out
}
