package app

import (
	"image"
	"image/color"
	"io"
	"runtime"
	"strings"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"github.com/oligo/gvcode"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/script"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

const exampleThemeFile = "themes/example-theme.css"

func (a *App) setCustomCSS(css string) {
	if strings.TrimSpace(css) == "" {
		css = ""
	}
	a.customCSS = css
	a.setCodeScheme(a.codeScheme)
	a.saveSettings()
}

func (a *App) openCSSDialog() {
	ed := &gvcode.Editor{}
	ed.WithOptions(gvcode.WrapLine(false), gvcode.WithFont(font.Font{Typeface: "chevyray"}), gvcode.WithTextSize(unit.Sp(12)), gvcode.WithLineHeight(0, 16.0/12.0), gvcode.WithTabWidth(4), gvcode.WithSoftTab(true),
		gvcode.WithLineNumber(true), gvcode.WithGutterGap(unit.Dp(16)), gvcode.WithColorScheme(codeColorScheme(codeSchemeName)), gvcode.WithDefaultGutters())
	ed.SetText(a.customCSS)
	ed.SetSyntaxTokens(script.HighlightCSS(a.customCSS)...)
	a.cssHighlighted = a.customCSS
	a.cssEditor, a.menu, a.dropdownID = ed, "", ""
}

func (a *App) exportFile(name string, data []byte) {
	if runtime.GOOS == "js" {
		downloadFile(name, data)
		return
	}
	a.saveBytesNative(name, data)
}

func (a *App) importCSS() {
	ex, ed := a.explorer, a.cssEditor
	if ex == nil {
		a.status = "Open dialog unavailable"
		return
	}
	go func() {
		file, err := chooseFile(ex, ".css")
		if err != nil || file == nil {
			return
		}
		data, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			return
		}
		a.queueUI(func() {
			ed.SetText(string(data))
			a.setCustomCSS(string(data))
		})
		if a.win != nil {
			a.win.Invalidate()
		}
	}()
}

func (a *App) drawCSSDialog(c *ui.Context, window image.Rectangle) {
	ed := a.cssEditor
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	r := centered(window, min(dp(660), window.Dx()-20), max(dp(280), window.Dy()*80/100))
	a.modalBackdrop(c, window)
	ui.MarkRect("cssDialog", r)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.Border)
	title := image.Rect(r.Min.X+2, r.Min.Y+2, r.Max.X-2, r.Min.Y+dp(36))
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	c.TextMid(image.Rect(title.Min.X+dp(12), title.Min.Y, title.Max.X, title.Max.Y), "Custom CSS", 13, c.Th.Text, ui.AlignStart)
	c.TextMid(image.Rect(title.Min.X, title.Min.Y, title.Max.X-dp(12), title.Max.Y), "applied over the color scheme", 11, c.Th.TextDim, ui.AlignEnd)
	footer := r.Max.Y - dp(46)
	area := image.Rect(r.Min.X+2, title.Max.Y, r.Max.X-2, footer)
	ui.Fill(c.Ops(), area, c.Th.InputBg)
	ui.MarkRect("cssEditor", area)
	func() {
		defer op.Offset(area.Min).Push(c.Ops()).Pop()
		defer clip.Rect(image.Rectangle{Max: area.Size()}).Push(c.Ops()).Pop()
		sub := c.Gtx
		sub.Constraints = layout.Exact(area.Size())
		for {
			if _, ok := ed.Update(sub); !ok {
				break
			}
		}
		if text := ed.Text(); text != a.cssHighlighted {
			a.cssHighlighted = text
			ed.SetSyntaxTokens(script.HighlightCSS(text)...)
		}
		ed.Layout(sub, c.Fonts.Shaper)
	}()
	x := r.Min.X + dp(12)
	button := func(id, label string, bg, fg color.NRGBA, right bool) bool {
		width := dp(72)
		br := image.Rect(x, footer+dp(10), x+width, footer+dp(36))
		if right {
			br = image.Rect(r.Max.X-dp(12)-width, br.Min.Y, r.Max.X-dp(12), br.Max.Y)
			if id == "cssClear" {
				br = br.Sub(image.Pt(width+dp(8), 0))
			}
		} else {
			x += width + dp(8)
		}
		ui.MarkRect(id, br)
		info, reg := a.area(id).Update(c.Gtx, br, pointer.CursorPointer)
		if info.Hover {
			bg = color.NRGBA{R: uint8(min(255, int(bg.R)+16)), G: uint8(min(255, int(bg.G)+16)), B: uint8(min(255, int(bg.B)+16)), A: 255}
		}
		ui.Fill(c.Ops(), br, bg)
		ui.Stroke(c.Ops(), br, 1, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 255})
		c.TextMid(br, label, 12, fg, ui.AlignCenter)
		reg()
		return info.Clicked
	}
	white, dark := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 255}, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 255}
	plain := color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}
	if button("cssApply", "Apply", color.NRGBA{R: 0x1a, G: 0x6b, B: 0x1a, A: 255}, white, false) {
		a.setCustomCSS(ed.Text())
	}
	if button("cssImport", "Import", dark, plain, false) {
		a.importCSS()
	}
	if button("cssExport", "Export", dark, plain, false) {
		a.exportFile("custom-theme.css", []byte(ed.Text()))
	}
	if button("cssExample", "Example", dark, color.NRGBA{R: 0x4a, G: 0x9e, B: 0xff, A: 255}, false) {
		if data, err := assets.Read(exampleThemeFile); err == nil {
			ed.SetText(string(data))
		} else {
			a.status = "Example theme unavailable: " + err.Error()
		}
	}
	if button("cssClear", "Clear", color.NRGBA{R: 0x6b, G: 0x1a, B: 0x1a, A: 255}, white, true) {
		ed.SetText("")
		a.setCustomCSS("")
	}
	if button("cssClose", "Close", dark, plain, true) {
		a.cssEditor = nil
	}
}
