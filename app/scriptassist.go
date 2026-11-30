package app

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"unicode"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"github.com/oligo/gvcode"
	"github.com/oligo/gvcode/addons/completion"
	"github.com/oligo/gvcode/textstyle/syntax"

	"github.com/MorenoLand/GScript.Suite2/script"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type scriptAssist struct {
	editor     *gvcode.Editor
	completion *completion.DefaultCompletion
	theme      *material.Theme
	popup      *completion.CompletionPopup
	hover      *refFunction
	pointer    image.Point
	anchor     image.Point
	confirmed  bool
	offset     int
}

// scriptCompletion records confirmed suggestions, which insert text without a change event.
type scriptCompletion struct {
	*completion.DefaultCompletion
	assist *scriptAssist
}

func (s scriptCompletion) OnConfirm(idx int) {
	s.DefaultCompletion.OnConfirm(idx)
	s.assist.confirmed = true
}

type scriptCompletor struct {
	app    *App
	editor *gvcode.Editor
}

func isScriptWord(r rune) bool {
	return r == '_' || r <= unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

func (s scriptCompletor) Trigger() gvcode.Trigger {
	t := gvcode.Trigger{Characters: []string{"$", "_"}, Policy: s}
	t.KeyBinding.Name, t.KeyBinding.Modifiers = key.NameSpace, key.ModShortcut
	return t
}

func (s scriptCompletor) CanStart(_ gvcode.Trigger, ctx gvcode.CompletionContext) bool {
	input := []rune(ctx.Input)
	if len(input) != 1 || input[0] != '$' && !isScriptWord(input[0]) {
		return false
	}
	caret := ctx.Position.Runes
	return input[0] == '$' || input[0] == '_' || !slices.ContainsFunc(script.Highlight(s.editor.Text()), func(t syntax.Token) bool {
		return t.Start < caret && (t.Scope == "comment" && caret <= t.End || t.Scope == "string" && caret < t.End)
	})
}

func (s scriptCompletor) PrefixRange(_ gvcode.Trigger, _ gvcode.CompletionTriggerKind, ctx gvcode.CompletionContext) gvcode.EditRange {
	line := []rune(s.editor.ReadTextBetween(ctx.Position.Runes-ctx.Position.Column, ctx.Position.Runes))
	n := 0
	for n < len(line) && isScriptWord(line[len(line)-1-n]) {
		n++
	}
	if n < len(line) && line[len(line)-1-n] == '$' {
		n++
	}
	start := ctx.Position
	start.Column, start.Runes = start.Column-n, start.Runes-n
	return gvcode.EditRange{Start: start, End: ctx.Position}
}

func (s scriptCompletor) ShouldCancel(_ gvcode.Trigger, kind gvcode.CompletionTriggerKind, _ string, ctx gvcode.CompletionContext, prefix string) bool {
	if input := []rune(ctx.Input); len(input) > 0 {
		return input[0] != '$' && !isScriptWord(input[0])
	}
	return prefix == "" && kind != gvcode.KeyTrigger
}

func (s scriptCompletor) Suggest(gvcode.CompletionContext) []gvcode.CompletionCandidate { return nil }

func (s scriptCompletor) FilterAndRank(prefix string, _ []gvcode.CompletionCandidate) []gvcode.CompletionCandidate {
	s.app.loadReference()
	return scriptSuggestions(s.app.ref.api, prefix)
}

func scriptSuggestions(list []refFunction, prefix string) []gvcode.CompletionCandidate {
	prefix = strings.ToLower(prefix)
	var out []gvcode.CompletionCandidate
	for _, f := range list {
		if !strings.HasPrefix(strings.ToLower(f.Name), prefix) {
			continue
		}
		c := gvcode.CompletionCandidate{Label: f.Name, Kind: "variable", Description: f.Scope, TextEdit: gvcode.TextEdit{NewText: f.Name}}
		if f.Returns != "" {
			c.Description = strings.TrimSpace(c.Description + " → " + f.Returns)
		}
		if !strings.HasPrefix(f.Name, "$") {
			params := make([]string, len(f.Params))
			for i, p := range f.Params {
				params[i] = fmt.Sprintf("${%d:%s}", i+1, strings.NewReplacer("$", "", "{", "", "}", "", `\`, "").Replace(fmt.Sprint(p)))
			}
			if len(params) == 0 {
				params = []string{"$0"}
			}
			c.Kind, c.TextFormat, c.TextEdit.NewText = "function", "Snippet", f.Name+"("+strings.Join(params, ", ")+")"
		}
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b gvcode.CompletionCandidate) int {
		return strings.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label))
	})
	return out
}

// hoverFunction finds the API entry for the word covering the rune offset.
func hoverFunction(list []refFunction, code string, off int) *refFunction {
	text := []rune(code)
	if off < 0 || off >= len(text) || !isScriptWord(text[off]) {
		return nil
	}
	from, to := off, off
	for from > 0 && isScriptWord(text[from-1]) {
		from--
	}
	for to < len(text) && isScriptWord(text[to]) {
		to++
	}
	for _, name := range []string{string(text[from:to]), "$" + string(text[from:to])} {
		if i := slices.IndexFunc(list, func(f refFunction) bool { return f.Name == name }); i >= 0 {
			return &list[i]
		}
	}
	return nil
}

func (a *App) newScriptAssist(ed *gvcode.Editor) *scriptAssist {
	s := &scriptAssist{editor: ed, completion: &completion.DefaultCompletion{Editor: ed}, theme: material.NewTheme()}
	cm := scriptCompletion{s.completion, s}
	s.popup = completion.NewCompletionPopup(ed, cm)
	_ = s.completion.AddCompletor(scriptCompletor{a, ed}, s.popup)
	ed.WithOptions(gvcode.WithAutoCompletion(cm))
	return s
}

// layoutScriptEditor draws a script editor with completion and hover help and reports edits.
func (a *App) layoutScriptEditor(c *ui.Context, area image.Rectangle, state **scriptAssist, ed *gvcode.Editor) (changed bool) {
	if *state == nil || (*state).editor != ed {
		*state = a.newScriptAssist(ed)
	}
	s := *state
	bg, fg, border, selected := c.Th.MenuBg, c.Th.MenuText, c.Th.BorderHover, c.Th.MenuHover
	if codeSchemeName == "Default" {
		bg, fg, border, selected = rgbColor(0x33322b), rgbColor(0xf8f8f2), rgbColor(0x555753), rgbColor(0x444444)
	}
	s.theme.Shaper, s.theme.Face = c.Fonts.Shaper, font.Typeface(c.Metrics.FontName)
	s.theme.Bg, s.theme.Fg, s.theme.ContrastBg = bg, fg, selected
	s.popup.Theme, s.popup.HighlightColor, s.popup.TextSize = s.theme, selected, 12
	s.popup.Size = image.Pt(min(c.Gtx.Dp(unit.Dp(430)), area.Dx()), min(c.Gtx.Dp(unit.Dp(200)), area.Dy()))
	for {
		e, ok := c.Gtx.Event(pointer.Filter{Target: s, Kinds: pointer.Move | pointer.Leave | pointer.Press})
		if !ok {
			break
		}
		if p, ok := e.(pointer.Event); ok {
			at := p.Position.Round().Add(area.Min)
			if moved := at.Sub(s.anchor); p.Kind != pointer.Move || absInt(moved.X) > c.Gtx.Dp(unit.Dp(24)) || absInt(moved.Y) > c.Gtx.Dp(unit.Dp(10)) {
				s.hover = nil
			}
			s.pointer = at
		}
	}
	func() {
		defer op.Offset(area.Min).Push(c.Ops()).Pop()
		defer clip.Rect(image.Rectangle{Max: area.Size()}).Push(c.Ops()).Pop()
		sub := c.Gtx
		sub.Constraints = layout.Exact(area.Size())
		for {
			evt, ok := ed.Update(sub)
			if !ok {
				break
			}
			switch e := evt.(type) {
			case gvcode.ChangeEvent:
				changed, s.hover = true, nil
				a.loadReference()
			case gvcode.HoverEvent:
				if a.loadReference(); !e.IsCancel {
					s.hover, s.anchor = hoverFunction(a.ref.api, ed.Text(), e.Pos.Runes), s.pointer
					c.Gtx.Execute(op.InvalidateCmd{})
				}
			}
		}
		ed.Layout(sub, c.Fonts.Shaper)
		defer pointer.PassOp{}.Push(c.Ops()).Pop()
		defer clip.Rect(image.Rectangle{Max: area.Size()}).Push(c.Ops()).Pop()
		event.Op(c.Ops(), s)
	}()
	if _, _, top, bottom := ed.ScrollRatio(); bottom-top > 0 && bottom-top < 1 {
		content := int(float32(area.Dy()) / (bottom - top))
		offset := clamp(int(top*float32(content)), 0, content-area.Dy())
		if offset != s.offset {
			s.offset, s.hover = offset, nil
		}
		next := offset
		if a.scrollBar(c, "codeScroll", area, &next, content); next != offset {
			ed.Scroll(c.Gtx, 0, float32(next-offset)/float32(content))
		}
	}
	if s.confirmed {
		s.confirmed, changed = false, true
		c.Gtx.Execute(op.InvalidateCmd{})
	}
	if changed {
		ed.SetSyntaxTokens(script.Highlight(ed.Text())...)
	}
	if s.hover != nil && !s.completion.IsActive() {
		a.drawScriptHover(c, area, s, bg, fg, border)
	}
	return changed
}

func (a *App) drawScriptHover(c *ui.Context, area image.Rectangle, s *scriptAssist, bg, fg, border color.NRGBA) {
	f, pad := s.hover, c.Gtx.Dp(unit.Dp(8))
	width := min(c.Gtx.Dp(unit.Dp(480)), area.Dx()-2*pad)
	head := f.signature()
	if f.Returns != "" {
		head += " → " + f.Returns
	}
	type row struct {
		text, face string
		col        color.NRGBA
	}
	var rows []row
	add := func(text, face string, col color.NRGBA) {
		for _, line := range c.Fonts.Wrap(c.Gtx, text, 12, face, width-2*pad) {
			rows = append(rows, row{line, face, col})
		}
	}
	add(strings.TrimSpace(head+"   "+f.Scope), c.Metrics.FontName, fg)
	if f.Description != "" {
		add(f.Description, c.Metrics.FontName, fg)
	}
	if f.Example != "" {
		for _, line := range strings.Split(strings.ReplaceAll(f.Example, "\t", "  "), "\n") {
			rows = append(rows, row{strings.TrimRight(line, "\r"), "monospace", rgbColor(codePalette(codeSchemeName).function)})
		}
	}
	lineH := c.Fonts.Measure(c.Gtx, "Ag", 12, c.Metrics.FontName, 1<<20, ui.AlignStart).Y + 2
	rows = rows[:min(len(rows), max(1, (area.Dy()-2*pad)/lineH))]
	size := image.Pt(width, len(rows)*lineH+2*pad)
	at := s.anchor.Add(image.Pt(0, -size.Y-pad))
	if at.Y < area.Min.Y {
		at.Y = min(s.anchor.Y+pad*2, area.Max.Y-size.Y)
	}
	at.X = max(area.Min.X, min(at.X, area.Max.X-size.X))
	box := image.Rectangle{Min: at, Max: at.Add(size)}
	ui.MarkRect("scriptHover", box)
	m := op.Record(c.Ops())
	ui.Fill(c.Ops(), box, bg)
	ui.Stroke(c.Ops(), box, 1, border)
	cl := clip.Rect(box).Push(c.Ops())
	for i, r := range rows {
		c.TextFont(image.Rect(box.Min.X+pad, box.Min.Y+pad+i*lineH, box.Min.X+4096, box.Min.Y+pad+(i+1)*lineH), r.text, 12, r.face, r.col, ui.AlignStart)
	}
	cl.Pop()
	op.Defer(c.Ops(), m.Stop())
}
