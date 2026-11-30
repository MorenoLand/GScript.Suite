package app

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/unit"
	"github.com/oligo/gvcode"
	gvcolor "github.com/oligo/gvcode/color"
	"github.com/oligo/gvcode/textstyle/syntax"

	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/script"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type scriptDoc struct {
	owner  *Doc
	npc    int
	editor *gvcode.Editor
	assist *scriptAssist
	dirty  bool
}

func (a *App) openScript(owner *Doc, npc int) {
	if owner == nil || owner.Level == nil || npc < 0 || npc >= len(owner.Level.Level.Objects) {
		return
	}
	for i, d := range a.docs {
		if d.Kind == KindScript && d.Script != nil && d.Script.owner == owner && d.Script.npc == npc {
			a.active = i
			return
		}
	}
	obj := owner.Level.Level.Objects[npc]
	title := "NPC Script"
	if obj.Image != "" {
		title = obj.Image
	}
	name := fmt.Sprintf("%s [%d]", title, npc)
	d := &Doc{Kind: KindScript, Title: name, Script: &scriptDoc{owner: owner, npc: npc}}
	d.Script.editor = newScriptEditor(obj.Code)
	a.openDocument(d)
}

func newScriptEditor(code string) *gvcode.Editor {
	ed := &gvcode.Editor{}
	scheme := codeColorScheme(codeSchemeName)
	ed.WithOptions(
		gvcode.WrapLine(false),
		gvcode.WithFont(font.Font{Typeface: "monospace"}),
		gvcode.WithTextSize(unit.Sp(12)),
		gvcode.WithLineHeight(0, 1.35),
		gvcode.WithTabWidth(2),
		gvcode.WithSoftTab(true),
		gvcode.WithLineNumber(true),
		gvcode.WithGutterGap(unit.Dp(10)),
		gvcode.WithColorScheme(scheme),
		gvcode.WithDefaultGutters(),
	)
	ed.SetText(code)
	ed.SetSyntaxTokens(script.Highlight(code)...)
	return ed
}

var codeSchemeName = "Default"

type codeColors struct {
	bg, fg, selection, line, lineNumber, comment, quoted, number, keyword, builtin, extras, function, property, operator, delimiter uint32
}

var codeSchemeSurfaces = map[string][2]uint32{
	"Fusion Dark": {0x1e1e1e, 0xe8e8e8}, "Dark Style": {0x1e1e1e, 0xcccccc}, "Dark Orange": {0x2a1f1a, 0xffaa55}, "Aqua": {0x0a1a1f, 0x55ffff}, "Elegant Dark": {0x1a1a1a, 0xe8e8e8},
	"Material Dark": {0x121212, 0xffffff}, "Ayu Mirage": {0x1f2430, 0xcbccc6}, "Dracula": {0x282a36, 0xf8f8f2},
}

// codePalette returns the editor colors the Suite uses for a color scheme.
func codePalette(name string) codeColors {
	if name == "Fusion Light" || name == "Light Style" {
		return codeColors{0xffffff, 0x1a1a1a, 0xcfe3ff, 0xf5f5f5, 0x888888, 0x68707a, 0x8a5a00, 0x7a38a8, 0xb00045, 0x6b2f92, 0xa04d00, 0x23753d, 0x1d6a85, 0x9a1743, 0x303030}
	}
	if s, ok := codeSchemeSurfaces[name]; ok {
		return codeColors{s[0], s[1], 0x264f78, s[0], 0x858585, 0x75715e, 0xe6db74, 0xbe84ff, 0xf92672, 0xbe84ff, 0xf92672, 0xa6e22b, 0x74b0df, s[1], 0xdcdcdc}
	}
	return codeColors{0x33322b, 0xf8f8f2, 0x444444, 0x333333, 0xbebeba, 0x75715e, 0xe6db74, 0xbe84ff, 0xf92672, 0xbe84ff, 0xf57900, 0xa6e22b, 0x3f8c61, 0xf92672, 0xffffff}
}

func rgbColor(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}
}

func codeColorScheme(name string) syntax.ColorScheme {
	p := codePalette(name)
	at := func(v uint32) gvcolor.Color { return gvcolor.MakeColor(rgbColor(v)) }
	s := syntax.ColorScheme{Name: "gsuite-" + name}
	s.Foreground = at(p.fg)
	s.Background = at(p.bg)
	s.SelectColor = at(p.selection)
	s.LineColor = at(p.line).MulAlpha(0x90)
	s.LineNumberColor = at(p.lineNumber)
	for scope, v := range map[syntax.StyleScope]uint32{"comment": p.comment, "string": p.quoted, "number": p.number, "number.float": p.number, "keyword": p.keyword, "keyword.memory": p.keyword, "keyword.builtin": p.builtin, "keyword.extras": p.extras, "function.call": p.function, "variable.property": p.property, "operator": p.operator, "delimiter": p.delimiter} {
		s.AddStyle(scope, 0, at(v), gvcolor.Color{})
	}
	return s
}

func (a *App) setCodeScheme(name string) {
	if name == "" {
		name = "Default"
	}
	codeSchemeName = name
	a.codeScheme = name
	a.setTheme(name)
	scheme := codeColorScheme(name)
	for _, d := range a.docs {
		if d.Script != nil && d.Script.editor != nil {
			d.Script.editor.WithOptions(gvcode.WithColorScheme(scheme))
		}
	}
	if a.tool.beautify.Input != nil {
		a.tool.beautify.Input.WithOptions(gvcode.WithColorScheme(scheme))
	}
	if a.tool.beautify.Output != nil {
		a.tool.beautify.Output.WithOptions(gvcode.WithColorScheme(scheme))
	}
}

func (a *App) activeScript() (*scriptDoc, *Doc) {
	if a.active < 0 || a.active >= len(a.docs) {
		return nil, nil
	}
	d := a.docs[a.active]
	if d.Kind != KindScript || d.Script == nil {
		return nil, d
	}
	return d.Script, d
}

func (a *App) drawScript(c *ui.Context, r image.Rectangle) {
	sd, doc := a.activeScript()
	if sd == nil {
		a.drawEmpty(c, r)
		return
	}
	y := r.Min.Y
	toolbarH := c.Gtx.Metric.Dp(unit.Dp(42))
	tabsH := c.Gtx.Metric.Dp(unit.Dp(32))
	statusH := c.Gtx.Metric.Dp(unit.Dp(24))
	ui.Fill(c.Ops(), image.Rect(r.Min.X, y, r.Max.X, y+toolbarH), c.Th.Panel)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, y+toolbarH-1, r.Max.X, y+toolbarH), c.Th.Border)
	x := r.Min.X + 8
	bs := c.Gtx.Metric.Dp(unit.Dp(30))
	y2 := y + (toolbarH-bs)/2
	if c.Button(a.bs("scriptSave"), image.Rect(x, y2, x+bs, y2+bs), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("save", c.Th.Text), IconSize: 15, Tooltip: "Save (Ctrl+S)"}) {
		a.saveScriptDoc(doc, sd)
	}
	x += bs + 4
	if c.Button(a.bs("scriptBeautify"), image.Rect(x, y2, x+bs, y2+bs), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("code", c.Th.Text), IconSize: 15, Tooltip: "Beautify"}) {
		code := script.Beautify(sd.editor.Text(), "2")
		sd.editor.SetText(code)
		sd.dirty = true
		sd.editor.SetSyntaxTokens(script.Highlight(code)...)
	}
	x += bs + 4
	if c.Button(a.bs("scriptReference"), image.Rect(x, y2, x+bs, y2+bs), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("book-outline", c.Th.Text), IconSize: 15, SmoothIcon: true, Tooltip: "GScript Reference"}) {
		a.openReference()
	}
	x += bs + 4
	if c.Button(a.bs("scriptCopy"), image.Rect(x, y2, x+bs, y2+bs), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("copy", c.Th.Text), IconSize: 15, Tooltip: "Copy All"}) {
		c.Gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(sd.editor.Text()))})
		a.status = "Script copied"
	}
	x += bs + 4
	if c.Button(a.bs("scriptClose"), image.Rect(x, y2, x+bs, y2+bs), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("times", c.Th.Text), IconSize: 15, Tooltip: "Close"}) {
		a.closeDoc(a.active)
	}
	x += bs + 20
	c.Text(image.Rect(x, y, r.Max.X-10, y+toolbarH), doc.Title, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	y += toolbarH
	a.drawDocTabs(c, image.Rect(r.Min.X, y, r.Max.X, y+tabsH))
	y += tabsH
	area := image.Rect(r.Min.X, y, r.Max.X, r.Max.Y-statusH)
	ui.Fill(c.Ops(), area, color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 255})
	if a.layoutScriptEditor(c, area, &sd.assist, sd.editor) {
		sd.dirty = true
		doc.Title = titleWithStar(doc.Title)
	}
	status := image.Rect(r.Min.X, r.Max.Y-statusH, r.Max.X, r.Max.Y)
	ui.Fill(c.Ops(), status, c.Th.PanelHeader)
	line, col := sd.editor.CaretPos()
	c.Text(image.Rect(status.Min.X+8, status.Min.Y, status.Max.X-8, status.Max.Y), fmt.Sprintf("Line %d, Col %d   GS2   %s", line+1, col+1, filepath.Base(doc.Title)), c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
	if sd.dirty {
		c.Text(status, "modified", c.Metrics.SmallSize, c.Th.Warning, ui.AlignEnd)
	}
}

func titleWithStar(s string) string {
	if len(s) > 0 && s[0] == '*' {
		return s
	}
	return "*" + s
}

func (a *App) saveScriptDoc(doc *Doc, sd *scriptDoc) {
	if sd == nil || sd.owner == nil || sd.owner.Level == nil {
		return
	}
	if sd.npc < 0 || sd.npc >= len(sd.owner.Level.Level.Objects) {
		return
	}
	sd.owner.Level.Snapshot()
	sd.owner.Level.Level.Objects[sd.npc].Code = sd.editor.Text()
	sd.owner.Level.Dirty = true
	sd.owner.Level.Touch()
	sd.dirty = false
	doc.Title = trimStar(doc.Title)
	a.status = "Script saved"
}

func trimStar(s string) string {
	if len(s) > 0 && s[0] == '*' {
		return s[1:]
	}
	return s
}

func (a *App) openNPCScriptAt(tx, ty int) bool {
	d := a.docs[a.active]
	if d == nil || d.Level == nil {
		return false
	}
	for i, o := range d.Level.Level.Objects {
		if o.Type != levelfmt.ObjNPC {
			continue
		}
		if objectTileMatch(d.Level.Placed(o), tx, ty) {
			a.openNPCEditor(d, i)
			return true
		}
	}
	a.status = "No NPC at " + strconv.Itoa(tx) + ", " + strconv.Itoa(ty)
	return false
}
