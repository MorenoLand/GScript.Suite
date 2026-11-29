package app

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"github.com/oligo/gvcode"

	"github.com/MorenoLand/GScript.Suite2/script"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

const referenceAPI = "https://api.gscript.dev"

type refFunction struct {
	Name        string `json:"name"`
	Params      []any  `json:"params"`
	Returns     string `json:"returns"`
	Scope       string `json:"scope"`
	Description string `json:"description"`
	Example     string `json:"example"`
}

func (f refFunction) signature() string {
	params := make([]string, len(f.Params))
	for i, p := range f.Params {
		params[i] = fmt.Sprint(p)
	}
	return f.Name + "(" + strings.Join(params, ", ") + ")"
}

type refRowKind int

const (
	refRowHeading refRowKind = iota
	refRowNote
	refRowError
	refRowFolders
	refRowFunction
	refRowMatch
)

type refRow struct {
	kind       refRowKind
	label, sub string
	function   refFunction
	match      script.TextMatch
}

type refDetail int

const (
	refIntro refDetail = iota
	refShowFunction
	refShowFile
	refShowFolders
)

type scriptReference struct {
	open, placed, focus, folderSearch bool
	pos, grab                         image.Point
	dragging                          bool
	seen                              string
	due                               time.Time
	run, fileRun, scroll              int
	rows                              []refRow
	api                               []refFunction
	loading, failed                   bool
	detail                            refDetail
	function                          refFunction
	match                             script.TextMatch
	code                              *gvcode.Editor
	description                       widget.Selectable
	folders                           widget.Editor
	note                              string
}

func parseReference(data []byte) ([]refFunction, error) {
	var entries map[string]refFunction
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	list := make([]refFunction, 0, len(entries))
	for name, f := range entries {
		if f.Name == "" {
			f.Name = name
		}
		list = append(list, f)
	}
	return list, nil
}

func searchReference(list []refFunction, query string) []refFunction {
	wanted := strings.ToLower(strings.TrimSpace(query))
	terms := strings.Fields(wanted)
	rank := func(f refFunction) int {
		name := strings.ToLower(f.Name)
		switch {
		case name == wanted:
			return 0
		case strings.HasPrefix(name, wanted):
			return 1
		case strings.Contains(name, wanted):
			return 2
		}
		text := name + " " + strings.ToLower(f.Description)
		if len(terms) > 0 && !slices.ContainsFunc(terms, func(term string) bool { return !strings.Contains(text, term) }) {
			return 3
		}
		return -1
	}
	matches := slices.DeleteFunc(slices.Clone(list), func(f refFunction) bool { return rank(f) < 0 })
	slices.SortFunc(matches, func(a, b refFunction) int {
		if d := rank(a) - rank(b); d != 0 {
			return d
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return matches
}

func (a *App) openReference() {
	a.ref.open, a.ref.focus = true, true
	a.runReferenceSearch()
}

func (a *App) referenceAsync(work func() func()) {
	if a.uiQueue == nil {
		a.uiQueue = make(chan func(), 8)
	}
	queue, win := a.uiQueue, a.win
	go func() {
		queue <- work()
		if win != nil {
			win.Invalidate()
		}
	}()
}

func newReferenceViewer(code string, highlight bool) *gvcode.Editor {
	ed := &gvcode.Editor{}
	ed.WithOptions(
		gvcode.WrapLine(highlight),
		gvcode.WithFont(font.Font{Typeface: "monospace"}),
		gvcode.WithTextSize(unit.Sp(12)),
		gvcode.WithLineHeight(0, 1.35),
		gvcode.WithTabWidth(2),
		gvcode.WithColorScheme(codeColorScheme(codeSchemeName)),
	)
	ed.SetText(code)
	if highlight {
		ed.SetSyntaxTokens(script.Highlight(code)...)
	}
	ed.WithOptions(gvcode.ReadOnlyMode(true))
	return ed
}

func (a *App) showReferenceFunction(f refFunction) {
	s := &a.ref
	s.detail, s.function, s.code = refShowFunction, f, nil
	s.description.SetText(f.Description)
	if f.Example != "" {
		s.code = newReferenceViewer(f.Example, true)
	}
}

func (a *App) showReferenceFile(m script.TextMatch) {
	s := &a.ref
	s.detail, s.match, s.code = refShowFile, m, newReferenceViewer("Loading...", false)
	s.fileRun++
	run := s.fileRun
	a.referenceAsync(func() func() {
		data, err := os.ReadFile(m.Path)
		return func() {
			if run != s.fileRun || s.detail != refShowFile {
				return
			}
			if err != nil {
				s.code = newReferenceViewer(err.Error(), false)
				return
			}
			lines := strings.Split(string(data), "\n")
			from := max(0, m.Line-15)
			var b strings.Builder
			for i := from; i < min(len(lines), m.Line+45); i++ {
				fmt.Fprintf(&b, "%5d  %s\n", i+1, strings.TrimSuffix(lines[i], "\r"))
			}
			s.code = newReferenceViewer(b.String(), false)
		}
	})
}

func (a *App) showReferenceFolders() {
	a.ref.detail, a.ref.note = refShowFolders, ""
	a.ref.folders.SetText(strings.Join(a.scriptFolders, "\n"))
}

func (a *App) saveReferenceFolders() {
	var folders []string
	for _, line := range strings.Split(a.ref.folders.Text(), "\n") {
		if line = strings.TrimSpace(line); line != "" && !slices.Contains(folders, line) {
			folders = append(folders, line)
		}
	}
	a.scriptFolders = folders
	a.saveSettings()
	switch len(folders) {
	case 0:
		a.ref.note = "No folders are searched."
	case 1:
		a.ref.note = "Saved 1 folder."
	default:
		a.ref.note = fmt.Sprintf("Saved %d folders.", len(folders))
	}
	a.runReferenceSearch()
}

func (a *App) runReferenceSearch() {
	s := &a.ref
	s.run++
	s.scroll, s.due = 0, time.Time{}
	query := strings.TrimSpace(s.seen)
	if s.folderSearch {
		a.runReferenceFolderSearch(s.run, query)
		return
	}
	if query == "" {
		s.rows = []refRow{{kind: refRowNote, label: "Type a function name or a topic: showimg, timeout, setshape2, string functions, ..."}}
		return
	}
	if s.api != nil {
		a.showReferenceMatches(query)
		return
	}
	s.rows = []refRow{{kind: refRowNote, label: "Searching..."}}
	a.loadReference()
}

// loadReference fetches the function list once for the reference window and the script editors.
func (a *App) loadReference() {
	s := &a.ref
	if s.api != nil || s.loading || s.failed && !s.open {
		return
	}
	s.loading = true
	a.referenceAsync(func() func() {
		data, err := fetchBytes(referenceAPI)
		var list []refFunction
		if err == nil {
			list, err = parseReference(data)
		}
		return func() {
			s.loading, s.api, s.failed = false, list, err != nil
			if !s.open || s.folderSearch {
				return
			}
			if err != nil {
				s.rows = []refRow{{kind: refRowHeading, label: "Functions: api.gscript.dev could not be reached"}, {kind: refRowNote, label: "Nothing found."}}
				return
			}
			a.runReferenceSearch()
		}
	})
}

func (a *App) showReferenceMatches(query string) {
	matches := searchReference(a.ref.api, query)
	rows := []refRow{{kind: refRowHeading, label: fmt.Sprintf("Functions (api.gscript.dev): %d", len(matches))}}
	for _, f := range matches[:min(30, len(matches))] {
		rows = append(rows, refRow{kind: refRowFunction, label: f.signature(), sub: f.Scope, function: f})
	}
	if len(matches) == 0 {
		rows = append(rows, refRow{kind: refRowNote, label: "Nothing found."})
	} else if strings.EqualFold(matches[0].Name, query) {
		a.showReferenceFunction(matches[0])
	}
	a.ref.rows = rows
}

func (a *App) runReferenceFolderSearch(run int, query string) {
	s := &a.ref
	choose := refRow{kind: refRowFolders, label: "Choose folders..."}
	switch {
	case runtime.GOOS == "js":
		s.rows = []refRow{{kind: refRowNote, label: "Folders on your computer can be searched in the desktop app."}}
		return
	case len(a.scriptFolders) == 0:
		s.rows = []refRow{choose}
		a.showReferenceFolders()
		return
	case query == "":
		s.rows = []refRow{choose}
		return
	}
	s.rows = []refRow{{kind: refRowNote, label: "Searching..."}}
	folders := slices.Clone(a.scriptFolders)
	a.referenceAsync(func() func() {
		var found, failed []refRow
		for _, folder := range folders {
			matches, err := script.SearchWords(folder, strings.Fields(query), nil, 60-len(found))
			if err != nil {
				failed = append(failed, refRow{kind: refRowError, label: folder + ": " + err.Error()})
				continue
			}
			for _, m := range matches {
				parts := strings.Split(strings.ReplaceAll(m.Path, "\\", "/"), "/")
				found = append(found, refRow{kind: refRowMatch, label: strings.TrimSpace(m.Text), sub: fmt.Sprintf("%s:%d", strings.Join(parts[max(0, len(parts)-2):], "/"), m.Line), match: m})
			}
			if len(found) >= 60 {
				break
			}
		}
		return func() {
			if run != s.run {
				return
			}
			s.rows = append(append([]refRow{choose}, failed...), found...)
			if len(found) == 0 {
				s.rows = append(s.rows, refRow{kind: refRowNote, label: "Nothing found."})
			}
		}
	})
}

func (a *App) drawReference(c *ui.Context, window image.Rectangle) {
	s := &a.ref
	if !s.open {
		return
	}
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	size := image.Pt(min(dp(900), window.Dx()*94/100), min(dp(600), window.Dy()*88/100))
	if !s.placed {
		s.placed, s.pos = true, window.Min.Add(window.Size().Sub(size).Div(2))
	}
	s.pos.X, s.pos.Y = clamp(s.pos.X, window.Min.X, max(window.Min.X, window.Max.X-size.X)), clamp(s.pos.Y, window.Min.Y, max(window.Min.Y, window.Max.Y-size.Y))
	r := image.Rectangle{Min: s.pos, Max: s.pos.Add(size)}
	ui.MarkRect("ref.dialog", r)
	rgb := func(v uint32) color.NRGBA {
		return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}
	}
	_, block := a.area("ref.box").Update(c.Gtx, r, pointer.CursorDefault)
	block()
	ui.Fill(c.Ops(), r, rgb(0x252525))
	ui.Stroke(c.Ops(), r, 1, rgb(0x3a3a3a))
	button := func(id string, br image.Rectangle, label string, bg color.NRGBA) bool {
		ui.MarkRect(id, br)
		info, reg := a.area(id).Update(c.Gtx, br, pointer.CursorPointer)
		ui.Fill(c.Ops(), br, bg)
		ui.Fill(c.Ops(), image.Rect(br.Min.X, br.Max.Y-1, br.Max.X, br.Max.Y), rgb(0x0a0a0a))
		ui.Fill(c.Ops(), image.Rect(br.Max.X-1, br.Min.Y, br.Max.X, br.Max.Y), rgb(0x0a0a0a))
		ui.Fill(c.Ops(), image.Rect(br.Min.X, br.Min.Y, br.Max.X, br.Min.Y+1), rgb(0x555555))
		ui.Fill(c.Ops(), image.Rect(br.Min.X, br.Min.Y, br.Min.X+1, br.Max.Y), rgb(0x555555))
		c.TextMid(br, label, 12, rgb(0xdddddd), ui.AlignCenter)
		reg()
		return info.Clicked
	}
	title := image.Rect(r.Min.X+1, r.Min.Y+1, r.Max.X-1, r.Min.Y+dp(34))
	ui.MarkRect("ref.title", title)
	ui.Fill(c.Ops(), title, rgb(0x2a2a2a))
	ui.Fill(c.Ops(), image.Rect(title.Min.X, title.Max.Y-1, title.Max.X, title.Max.Y), rgb(0x111111))
	drag, dragReg := a.area("ref.drag").Update(c.Gtx, title, pointer.CursorAllScroll)
	dragReg()
	if drag.Started {
		s.dragging, s.grab = true, drag.Position
	}
	if s.dragging && drag.Dragging {
		s.pos = s.pos.Add(drag.Position.Sub(s.grab))
	}
	if drag.Released {
		s.dragging = false
	}
	ui.DrawIconSmooth(c.Ops(), a.icon("book-outline", rgb(0xdddddd)), image.Rect(title.Min.X+dp(10), title.Min.Y+dp(10), title.Min.X+dp(24), title.Min.Y+dp(24)))
	c.TextMid(image.Rect(title.Min.X+dp(30), title.Min.Y, title.Max.X-dp(50), title.Max.Y), "GScript Reference", 13, rgb(0xdddddd), ui.AlignStart)
	if button("ref.close", image.Rect(title.Max.X-dp(34), title.Min.Y+dp(6), title.Max.X-dp(10), title.Min.Y+dp(28)), "×", rgb(0x3a3a3a)) {
		s.open = false
		c.Gtx.Execute(key.FocusCmd{Tag: a})
	}
	bar := image.Rect(r.Min.X+1, title.Max.Y, r.Max.X-1, title.Max.Y+dp(45))
	ui.Fill(c.Ops(), image.Rect(bar.Min.X, bar.Max.Y-1, bar.Max.X, bar.Max.Y), rgb(0x111111))
	x := bar.Max.X - dp(10)
	for i, label := range []string{"My folders", "Functions"} {
		w := c.Fonts.Measure(c.Gtx, label, 12, c.Metrics.FontName, 1<<20, ui.AlignStart).X + dp(26)
		br := image.Rect(x-w, bar.Min.Y+dp(8), x, bar.Max.Y-dp(9))
		x -= w
		bg, folders := rgb(0x3a3a3a), i == 0
		if s.folderSearch == folders {
			bg = rgb(0x4169a8)
		}
		if button("ref.source:"+label, br, label, bg) {
			s.folderSearch = folders
			a.runReferenceSearch()
		}
	}
	in := a.input("ref.query")
	field := image.Rect(bar.Min.X+dp(9), bar.Min.Y+dp(8), x-dp(8), bar.Max.Y-dp(9))
	ui.MarkRect("ref.query", field)
	query, _ := c.InputSized(in, field, s.seen, "Search functions", 12, dp(8))
	for {
		ev, ok := c.Gtx.Event(key.Filter{Focus: &in.Editor, Name: key.NameEscape})
		if !ok {
			break
		}
		if ke, ok := ev.(key.Event); ok && ke.State == key.Press {
			s.open = false
			c.Gtx.Execute(key.FocusCmd{Tag: a})
		}
	}
	if s.focus {
		s.focus = false
		c.Gtx.Execute(key.FocusCmd{Tag: &in.Editor})
	}
	if query != "" && button("ref.clear", image.Rect(field.Max.X-dp(24), field.Min.Y+2, field.Max.X-2, field.Max.Y-2), "×", rgb(0x1a1a1a)) {
		in.SetText("")
		query, s.seen = "", ""
		c.Gtx.Execute(key.FocusCmd{Tag: &in.Editor})
		a.runReferenceSearch()
	}
	if query != s.seen {
		s.seen, s.due = query, c.Gtx.Now.Add(200*time.Millisecond)
	}
	if !s.due.IsZero() {
		if c.Gtx.Now.Before(s.due) {
			c.Gtx.Execute(op.InvalidateCmd{At: s.due})
		} else {
			a.runReferenceSearch()
		}
	}
	list := image.Rect(r.Min.X+1, bar.Max.Y, min(r.Min.X+1+dp(300), r.Max.X-1), r.Max.Y-1)
	ui.MarkRect("ref.results", list)
	ui.Fill(c.Ops(), list, rgb(0x1c1c1c))
	a.drawReferenceRows(c, list, rgb)
	ui.Fill(c.Ops(), image.Rect(list.Max.X, list.Min.Y, list.Max.X+1, list.Max.Y), rgb(0x111111))
	a.drawReferenceDetail(c, image.Rect(list.Max.X+1+dp(14), list.Min.Y+dp(12), r.Max.X-1-dp(14), r.Max.Y-1-dp(12)), rgb, button)
}

func (a *App) drawReferenceRows(c *ui.Context, list image.Rectangle, rgb func(uint32) color.NRGBA) {
	s := &a.ref
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	height := func(row refRow) int {
		switch row.kind {
		case refRowHeading:
			return dp(24)
		case refRowFunction, refRowMatch:
			return dp(45)
		case refRowFolders:
			return dp(33)
		}
		return c.Fonts.Measure(c.Gtx, row.label, 12, c.Metrics.FontName, list.Dx()-dp(20), ui.AlignStart).Y + dp(16)
	}
	total := 0
	for _, row := range s.rows {
		total += height(row)
	}
	area := a.area("ref.list")
	info, reg := area.Update(c.Gtx, list, pointer.CursorDefault)
	s.scroll = clamp(s.scroll+int(info.Scroll.Y), 0, max(0, total-list.Dy()))
	stack := clip.Rect(list).Push(c.Ops())
	y := list.Min.Y - s.scroll
	for i, row := range s.rows {
		rr := image.Rect(list.Min.X, y, list.Max.X, y+height(row))
		y = rr.Max.Y
		if rr.Max.Y < list.Min.Y || rr.Min.Y > list.Max.Y {
			continue
		}
		ui.MarkRect(fmt.Sprintf("ref.row:%d", i), rr)
		over := info.Hover && area.LastPos().In(rr)
		clickable := row.kind == refRowFunction || row.kind == refRowMatch || row.kind == refRowFolders
		if over && (row.kind == refRowFunction || row.kind == refRowMatch) {
			ui.Fill(c.Ops(), rr, rgb(0x333333))
		}
		inner := image.Rect(rr.Min.X+dp(10), rr.Min.Y+dp(6), rr.Max.X-dp(10), rr.Max.Y-dp(4))
		line := func(rect image.Rectangle, text string, size unit.Sp, col color.NRGBA) {
			defer clip.Rect(rect).Push(c.Ops()).Pop()
			c.Text(image.Rect(rect.Min.X, rect.Min.Y, rect.Min.X+4000, rect.Max.Y), text, size, col, ui.AlignStart)
		}
		switch row.kind {
		case refRowHeading:
			ui.Fill(c.Ops(), rr, rgb(0x202020))
			line(image.Rect(inner.Min.X, rr.Min.Y+dp(5), inner.Max.X, rr.Max.Y), row.label, 11, rgb(0xaaaaaa))
		case refRowNote:
			c.Text(image.Rect(inner.Min.X, rr.Min.Y+dp(8), inner.Max.X, rr.Max.Y), row.label, 12, rgb(0x777777), ui.AlignStart)
		case refRowError:
			c.Text(image.Rect(inner.Min.X, rr.Min.Y+dp(8), inner.Max.X, rr.Max.Y), row.label, 11, rgb(0xff7b72), ui.AlignStart)
		case refRowFolders:
			line(image.Rect(inner.Min.X, rr.Min.Y+dp(8), inner.Max.X, rr.Max.Y), row.label, 12, rgb(0x9cdcfe))
		default:
			col := rgb(0x9cdcfe)
			if row.kind == refRowMatch {
				col = rgb(0xce9178)
			}
			line(image.Rect(inner.Min.X, inner.Min.Y, inner.Max.X, inner.Min.Y+dp(18)), row.label, 12, col)
			line(image.Rect(inner.Min.X, inner.Min.Y+dp(19), inner.Max.X, inner.Max.Y), row.sub, 11, rgb(0x888888))
		}
		if row.kind != refRowHeading && row.kind != refRowNote {
			ui.Fill(c.Ops(), image.Rect(rr.Min.X, rr.Max.Y-1, rr.Max.X, rr.Max.Y), rgb(0x101010))
		}
		if clickable && info.Clicked && info.Position.Add(list.Min).In(rr) {
			switch row.kind {
			case refRowFunction:
				a.showReferenceFunction(row.function)
			case refRowMatch:
				a.showReferenceFile(row.match)
			default:
				a.showReferenceFolders()
			}
			c.Gtx.Execute(op.InvalidateCmd{})
		}
	}
	stack.Pop()
	reg()
	if total > list.Dy() {
		s.scroll = clamp(c.Scrollbar(a.bs("ref.scroll"), image.Rect(list.Max.X-dp(8), list.Min.Y, list.Max.X, list.Max.Y), s.scroll, total, list.Dy()), 0, total-list.Dy())
	}
}

func (a *App) drawReferenceDetail(c *ui.Context, r image.Rectangle, rgb func(uint32) color.NRGBA, button func(string, image.Rectangle, string, color.NRGBA) bool) {
	s := &a.ref
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	if r.Dx() < dp(40) {
		return
	}
	defer clip.Rect(r.Inset(-1)).Push(c.Ops()).Pop()
	y := r.Min.Y
	text := func(value string, size unit.Sp, col color.NRGBA) {
		y += c.Text(image.Rect(r.Min.X, y, r.Max.X, r.Max.Y), value, size, col, ui.AlignStart).Y
	}
	box := func(br image.Rectangle) {
		ui.Fill(c.Ops(), br, rgb(0x141414))
		ui.Stroke(c.Ops(), br, 1, rgb(0x333333))
	}
	viewer := func(vr image.Rectangle) {
		if s.code == nil || vr.Dx() <= 0 || vr.Dy() <= 0 {
			return
		}
		ui.MarkRect("ref.code", vr)
		defer op.Offset(vr.Min).Push(c.Ops()).Pop()
		defer clip.Rect(image.Rectangle{Max: vr.Size()}).Push(c.Ops()).Pop()
		sub := c.Gtx
		sub.Constraints = layout.Exact(vr.Size())
		for {
			if _, ok := s.code.Update(sub); !ok {
				break
			}
		}
		s.code.Layout(sub, c.Fonts.Shaper)
	}
	switch s.detail {
	case refIntro:
		text("Look up GraalScript functions at api.gscript.dev, or search folders of your own scripts.", 12, rgb(0x777777))
	case refShowFunction:
		f := s.function
		text(f.signature(), 14, rgb(0x9cdcfe))
		info := f.Scope
		if f.Returns != "" {
			info = "returns " + f.Returns
			if f.Scope != "" {
				info += " · " + f.Scope
			}
		}
		y += dp(4)
		text(info, 12, rgb(0xaaaaaa))
		y += dp(10)
		footer := r.Max.Y - dp(18)
		limit := footer - y - dp(8)
		if s.code != nil {
			limit = limit * 55 / 100
		}
		func() {
			defer op.Offset(image.Pt(r.Min.X, y)).Push(c.Ops()).Pop()
			sub := c.Gtx
			sub.Constraints = layout.Constraints{Max: image.Pt(r.Dx(), max(0, limit))}
			defer clip.Rect(image.Rectangle{Max: sub.Constraints.Max}).Push(c.Ops()).Pop()
			material := func(col color.NRGBA) op.CallOp {
				m := op.Record(c.Ops())
				paint.ColorOp{Color: col}.Add(c.Ops())
				return m.Stop()
			}
			textColor, selection := material(rgb(0xdddddd)), material(c.Th.SelectionBg)
			dims := s.description.Layout(sub, c.Fonts.Shaper, c.Fonts.Face(c.Metrics.FontName), 12, textColor, selection)
			y += min(dims.Size.Y, sub.Constraints.Max.Y)
		}()
		if s.code != nil {
			y += dp(12)
			text("Example", 12, rgb(0xaaaaaa))
			y += dp(4)
			br := image.Rect(r.Min.X, y, r.Max.X, min(footer-dp(8), y+(strings.Count(f.Example, "\n")+2)*dp(17)+dp(16)))
			if br.Dy() > dp(20) {
				box(br)
				viewer(br.Inset(dp(8)))
			}
		}
		c.Text(image.Rect(r.Min.X, footer, r.Max.X, r.Max.Y), "From api.gscript.dev", 12, rgb(0x777777), ui.AlignStart)
	case refShowFile:
		text(s.match.Path, 13, rgb(0xce9178))
		y += dp(4)
		text(fmt.Sprintf("line %d · from your own folders, not verified", s.match.Line), 12, rgb(0xaaaaaa))
		y += dp(10)
		viewer(image.Rect(r.Min.X, y, r.Max.X, r.Max.Y))
		if button("ref.copyPath", image.Rect(r.Max.X-dp(90), r.Min.Y+dp(18), r.Max.X, r.Min.Y+dp(42)), "Copy path", rgb(0x3a3a3a)) {
			c.Gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(s.match.Path))})
		}
	case refShowFolders:
		text("My folders", 13, rgb(0xdcdcaa))
		y += dp(6)
		text("Folders on this computer to search for examples, one per line: a checkout of a script repository whose refs/ folder holds real scripts, or your own server's scripts. Nothing in them is verified.", 12, rgb(0xaaaaaa))
		y += dp(8)
		field := image.Rect(r.Min.X, y, r.Max.X, min(r.Max.Y, y+dp(110)))
		ui.MarkRect("ref.folders", field)
		ui.Fill(c.Ops(), field, rgb(0x1a1a1a))
		ui.Stroke(c.Ops(), field, 1, rgb(0x3a3a3a))
		func() {
			inner := field.Inset(dp(6))
			defer op.Offset(inner.Min).Push(c.Ops()).Pop()
			defer clip.Rect(image.Rectangle{Max: inner.Size()}).Push(c.Ops()).Pop()
			sub := c.Gtx
			sub.Constraints = layout.Exact(inner.Size())
			material := func(col color.NRGBA) op.CallOp {
				m := op.Record(c.Ops())
				paint.ColorOp{Color: col}.Add(c.Ops())
				return m.Stop()
			}
			textColor, selection := material(rgb(0xdddddd)), material(c.Th.SelectionBg)
			s.folders.Layout(sub, c.Fonts.Shaper, font.Font{Typeface: "monospace"}, 12, textColor, selection)
		}()
		y = field.Max.Y + dp(8)
		save := image.Rect(r.Min.X, y, r.Min.X+dp(62), y+dp(25))
		if button("ref.saveFolders", save, "Save", rgb(0x3a3a3a)) {
			a.saveReferenceFolders()
		}
		c.TextMid(image.Rect(save.Max.X+dp(8), save.Min.Y, r.Max.X, save.Max.Y), s.note, 12, rgb(0x888888), ui.AlignStart)
	}
}
