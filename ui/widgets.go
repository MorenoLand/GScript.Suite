package ui

import (
	"image"
	"image/color"
	"strconv"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/MorenoLand/GScript.Suite2/theme"
)

// Context carries everything a view needs to draw one frame.
type Context struct {
	Gtx     layout.Context
	Th      *theme.Palette
	Metrics theme.Metrics
	Fonts   *Fonts
	// Invalidate asks the window for another frame.
	Invalidate func()
	// Perform asks the platform window to minimize/maximize/close.
	Perform func(action interface{})
}

// Ops returns the frame operations.
func (c *Context) Ops() *op.Ops { return c.Gtx.Ops }

// TextMid draws single-line text vertically centred in r.
func (c *Context) TextMid(r image.Rectangle, s string, size unit.Sp, col color.NRGBA, align TextAlign) image.Point {
	if s == "" {
		return image.Point{}
	}
	h := c.Fonts.Measure(c.Gtx, s, size, c.Metrics.FontName, 1<<20, AlignStart).Y
	y := r.Min.Y + (r.Dy()-h)/2
	return c.Text(image.Rect(r.Min.X, y, r.Max.X, y+h+2), s, size, col, align)
}

// Text draws text in r, honouring alignment, and returns the measured size.
func (c *Context) Text(r image.Rectangle, s string, size unit.Sp, col color.NRGBA, align TextAlign) image.Point {
	if s == "" {
		return image.Point{}
	}
	dx := 0
	if align != AlignStart {
		w := c.Fonts.Measure(c.Gtx, s, size, c.Metrics.FontName, 1<<20, AlignStart).X
		if align == AlignCenter {
			dx = (r.Dx() - w) / 2
		} else {
			dx = r.Dx() - w
		}
	}
	defer op.Offset(image.Pt(r.Min.X+dx, r.Min.Y)).Push(c.Gtx.Ops).Pop()
	if c.Metrics.FontStyle&2 != 0 {
		defer op.Affine(f32.Affine2D{}.Shear(f32.Pt(0, 0), -0.22, 0)).Push(c.Gtx.Ops).Pop()
	}
	sz := c.Fonts.Text(c.Gtx, s, size, c.Metrics.FontName, col, r.Dx(), AlignStart)
	if c.Metrics.FontStyle&1 != 0 {
		defer op.Offset(image.Pt(1, 0)).Push(c.Gtx.Ops).Pop()
		c.Fonts.Text(c.Gtx, s, size, c.Metrics.FontName, col, r.Dx(), AlignStart)
	}
	return sz
}

// TextFont draws text in a specific typeface.
func (c *Context) TextFont(r image.Rectangle, s string, size unit.Sp, typeface string, col color.NRGBA, align TextAlign) image.Point {
	if s == "" {
		return image.Point{}
	}
	defer op.Offset(r.Min).Push(c.Gtx.Ops).Pop()
	if c.Metrics.FontStyle&2 != 0 {
		defer op.Affine(f32.Affine2D{}.Shear(f32.Pt(0, 0), -0.22, 0)).Push(c.Gtx.Ops).Pop()
	}
	sz := c.Fonts.Text(c.Gtx, s, size, typeface, col, r.Dx(), align)
	if c.Metrics.FontStyle&1 != 0 {
		defer op.Offset(image.Pt(1, 0)).Push(c.Gtx.Ops).Pop()
		c.Fonts.Text(c.Gtx, s, size, typeface, col, r.Dx(), align)
	}
	return sz
}

// TextShadow draws text with a 1px black offset, matching the CSS text-shadow
// used by sprite labels.
func (c *Context) TextShadow(r image.Rectangle, s string, size unit.Sp, col color.NRGBA, align TextAlign) image.Point {
	shadow := image.Rect(r.Min.X+1, r.Min.Y+1, r.Max.X+1, r.Max.Y+1)
	c.Text(shadow, s, size, color.NRGBA{A: 220}, align)
	return c.Text(r, s, size, col, align)
}

// ButtonKind selects a stock button appearance.
type ButtonKind int

const (
	ButtonToolbar ButtonKind = iota
	ButtonSmall
	ButtonDialog
	ButtonTitleBar
	ButtonWindow
	ButtonWindowClose
	ButtonFlat
)

// ButtonState is persistent state for one button.
type ButtonState struct {
	Area   PointerArea
	Active bool
	Name   string
	muted  bool
}

// ButtonOptions configures a drawn button.
type ButtonOptions struct {
	Kind       ButtonKind
	Icon       image.Image
	IconSize   int
	Active     bool
	Disabled   bool
	Tooltip    string
	Bold       bool
	PadX       int
	AlignLeft  bool
	ActiveFill color.NRGBA
	ActiveText color.NRGBA
	SmoothIcon bool
}

// Button draws a GSuite-style button and reports a click.
func (c *Context) Button(st *ButtonState, r image.Rectangle, label string, opt ButtonOptions) bool {
	if r.Empty() {
		return false
	}
	MarkRect(st.Name, r)
	info, register := st.Area.Update(c.Gtx, r, pointer.CursorPointer)
	hover := info.Hover
	pressed := info.Pressed && hover
	enabled := !opt.Disabled
	if st.muted = hover && (st.muted || info.Pressed || info.Started || info.Clicked); hover && !st.muted && opt.Tooltip != "" {
		Tooltip(opt.Tooltip, st.Area.LastPos())
	}
	th := c.Th
	fill, light, dark, textCol := th.PanelRaised, th.BorderLight, th.Border, th.Text
	border := true
	switch opt.Kind {
	case ButtonToolbar:
		fill, light, dark, textCol = th.PanelHeader, th.BorderLight, th.Border, th.Text
	case ButtonSmall:
		fill, light, dark = th.Panel, th.BorderLight, th.Border
		textCol = th.Text
	case ButtonDialog:
		fill, light, dark = th.InputBg, th.BorderLight, th.Border
		textCol = th.TextOn
	case ButtonTitleBar:
		fill, textCol = color.NRGBA{}, th.ChromeText
		border = false
		if hover {
			fill = th.ChromeHover
		}
		if pressed {
			fill = theme.Mix(th.ChromeHover, th.WindowBg, 0.35)
		}
	case ButtonWindow:
		fill, textCol = color.NRGBA{}, th.ChromeText
		border = false
		if hover {
			fill = th.ChromeHover
			textCol = th.Text
		}
	case ButtonWindowClose:
		fill, textCol = color.NRGBA{}, th.ChromeText
		border = false
		if hover {
			fill = th.CloseHover
			textCol = theme.Default.TextOn
		}
	case ButtonFlat:
		fill, textCol = color.NRGBA{}, th.Text
		border = false
		if hover {
			fill = th.PanelRaised
		}
	}
	if opt.Active {
		if opt.ActiveFill.A != 0 {
			fill = opt.ActiveFill
			if opt.ActiveText.A != 0 {
				textCol = opt.ActiveText
			}
		} else {
			fill = th.AccentDark
			textCol = th.TextOn
			light = th.Accent
			dark = th.Border
		}
	}
	if hover && opt.Kind != ButtonTitleBar && opt.Kind != ButtonWindow && opt.Kind != ButtonWindowClose {
		fill = theme.Mix(fill, th.PanelRaised, 0.8)
	}
	if pressed && opt.Kind != ButtonTitleBar && opt.Kind != ButtonWindow && opt.Kind != ButtonWindowClose {
		fill = theme.Mix(fill, th.Border, 0.45)
	}
	if !enabled && opt.Kind != ButtonTitleBar {
		textCol = th.TextFaint
	}
	switch {
	case opt.Kind == ButtonTitleBar || opt.Kind == ButtonWindow || opt.Kind == ButtonWindowClose:
		Fill(c.Gtx.Ops, r, fill)
	case opt.Kind == ButtonFlat:
		Fill(c.Gtx.Ops, r, fill)
	default:
		if border && pressed {
			Sunken(c.Gtx.Ops, r, fill, light, dark)
		} else if border {
			Raised(c.Gtx.Ops, r, fill, light, dark)
		} else {
			Fill(c.Gtx.Ops, r, fill)
		}
	}

	pad := 8
	if opt.PadX > 0 {
		pad = opt.PadX
	}
	content := image.Rect(r.Min.X+pad, r.Min.Y, r.Max.X-pad, r.Max.Y)
	if opt.Icon != nil {
		is := opt.IconSize
		if is == 0 {
			is = 16
		}
		if opt.Kind == ButtonTitleBar {
			is = 20
		}
		if label == "" {
			ir := image.Rect(
				r.Min.X+(r.Dx()-is)/2, r.Min.Y+(r.Dy()-is)/2,
				r.Min.X+(r.Dx()-is)/2+is, r.Min.Y+(r.Dy()-is)/2+is)
			if opt.SmoothIcon {
				DrawIconSmooth(c.Gtx.Ops, opt.Icon, ir)
			} else {
				DrawIcon(c.Gtx.Ops, opt.Icon, ir)
			}
		} else {
			iw := is + 6
			total := 0
			if label != "" {
				total = c.Fonts.Measure(c.Gtx, label, c.Metrics.BodySize, c.Metrics.FontName, 1<<20, AlignStart).X
			}
			start := r.Min.X + (r.Dx()-(total+iw))/2
			DrawIcon(c.Gtx.Ops, opt.Icon, image.Rect(start, r.Min.Y+(r.Dy()-is)/2, start+is, r.Min.Y+(r.Dy()-is)/2+is))
			content = image.Rect(start+iw, r.Min.Y, r.Max.X, r.Max.Y)
		}
	}
	if label != "" {
		h := c.Fonts.Measure(c.Gtx, label, c.Metrics.BodySize, c.Metrics.FontName, 1<<20, AlignStart).Y
		ly := r.Min.Y + (r.Dy()-h)/2
		align := AlignCenter
		if opt.AlignLeft {
			align = AlignStart
		}
		c.Text(image.Rect(content.Min.X, ly, content.Max.X, ly+h+2), label, c.Metrics.BodySize, textCol, align)
	}
	register()
	return info.Clicked && enabled
}

func hexColor(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}
}

func (c *Context) VSpace(h int) image.Rectangle { return image.Rect(0, 0, 0, h) }

// IconButton draws an icon-only toolbar button.
func (c *Context) IconButton(st *ButtonState, r image.Rectangle, icon image.Image, active bool) bool {
	return c.Button(st, r, "", ButtonOptions{Kind: ButtonToolbar, Icon: icon, IconSize: 16, Active: active})
}

// Label draws a label with a vertical offset.
func (c *Context) Label(r image.Rectangle, s string, col color.NRGBA) image.Point {
	return c.Text(r, s, c.Metrics.BodySize, col, AlignStart)
}

// LabelDim draws a dimmed label.
func (c *Context) LabelDim(r image.Rectangle, s string) image.Point {
	return c.Label(r, s, c.Th.TextDim)
}

// SectionHeader draws a bold settings header.
func (c *Context) SectionHeader(r image.Rectangle, s string) {
	c.Text(r, s, c.Metrics.BodySize, c.Th.Text, AlignStart)
	Fill(c.Gtx.Ops, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), c.Th.Border)
}

// Checkbox draws a GSuite checkbox. Returns the new value.
func (c *Context) Checkbox(st *ButtonState, r image.Rectangle, label string, value bool) bool {
	MarkRect(st.Name, r)
	info, register := st.Area.Update(c.Gtx, r, pointer.CursorPointer)
	box := image.Rect(r.Min.X, r.Min.Y+(r.Dy()-13)/2, r.Min.X+13, r.Min.Y+(r.Dy()-13)/2+13)
	fill := c.Th.InputBg
	if info.Hover {
		fill = c.Th.PanelRaised
	}
	Sunken(c.Gtx.Ops, box, fill, c.Th.BorderLight, c.Th.Border)
	if value {
		c.Text(image.Rect(box.Min.X, box.Min.Y-1, box.Max.X, box.Max.Y+2), "\u2713", c.Metrics.BodySize, c.Th.CheckboxMark, AlignCenter)
	}
	if label != "" {
		c.TextMid(image.Rect(box.Max.X+8, r.Min.Y, r.Max.X, r.Max.Y), label, c.Metrics.BodySize, c.Th.Text, AlignStart)
	}
	register()
	if info.Clicked {
		return !value
	}
	return value
}

// SliderState is persistent slider state.
type SliderState struct {
	Area PointerArea
	Drag bool
}

// Slider draws a horizontal slider and returns the new value.
func (c *Context) Slider(st *SliderState, r image.Rectangle, value, minV, maxV float64) float64 {
	if maxV <= minV {
		return value
	}
	info, register := st.Area.Update(c.Gtx, r, pointer.CursorPointer)
	if info.Pressed {
		st.Drag = true
	}
	if info.Released {
		st.Drag = false
	}
	if st.Drag && info.Position.X >= 0 {
		f := float64(info.Position.X) / float64(max(1, r.Dx()))
		if f < 0 {
			f = 0
		}
		if f > 1 {
			f = 1
		}
		value = minV + f*(maxV-minV)
	}
	track := image.Rect(r.Min.X, r.Min.Y+r.Dy()/2-4, r.Max.X, r.Min.Y+r.Dy()/2+4)
	Sunken(c.Gtx.Ops, track, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
	f := (value - minV) / (maxV - minV)
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	thumbX := track.Min.X + int(f*float64(track.Dx()-12))
	thumb := image.Rect(thumbX, r.Min.Y+r.Dy()/2-8, thumbX+12, r.Min.Y+r.Dy()/2+8)
	Raised(c.Gtx.Ops, thumb, c.Th.PanelRaised, c.Th.BorderLight, c.Th.Border)
	if info.Hover || st.Drag {
		Stroke(c.Gtx.Ops, thumb, 1, c.Th.Accent)
	}
	register()
	return value
}

// InputState wraps a single-line native text editor.
type InputState struct {
	Editor widget.Editor
	Area   PointerArea
	init   bool
}

// SetText initialises the input with text.
func (s *InputState) SetText(text string) {
	s.init = true
	s.Editor.SingleLine = true
	s.Editor.Submit = true
	s.Editor.SetText(text)
}

// Input draws a text field and returns the current text.
func (c *Context) Input(st *InputState, r image.Rectangle, text, hint string) (string, bool) {
	return c.InputSized(st, r, text, hint, c.Metrics.BodySize, 8)
}

// InputSized draws a text field with a custom font size and text inset.
func (c *Context) InputSized(st *InputState, r image.Rectangle, text, hint string, size unit.Sp, inset int) (string, bool) {
	if !st.init {
		st.init = true
		st.Editor.SingleLine = true
		st.Editor.Submit = true
		st.Editor.SetText(text)
	}
	info, register := st.Area.Update(c.Gtx, r, pointer.CursorText)
	if info.Clicked {
		c.Gtx.Execute(key.FocusCmd{Tag: &st.Editor})
		c.Gtx.Execute(key.SoftKeyboardCmd{Show: true})
	}
	fill := c.Th.InputBg
	Sunken(c.Gtx.Ops, r, fill, c.Th.BorderLight, c.Th.Border)
	if info.Hover || c.Gtx.Focused(&st.Editor) {
		Stroke(c.Gtx.Ops, r, 1, c.Th.InputFocus)
	}
	lineH := c.Fonts.Measure(c.Gtx, "Ag", size, c.Metrics.FontName, 1<<20, AlignStart).Y
	if lineH < 1 {
		lineH = c.Gtx.Metric.Sp(size)
	}
	if lineH+2 > r.Dy() {
		lineH = max(1, r.Dy()-2)
	}
	top := r.Min.Y + (r.Dy()-(lineH+2))/2
	if top < r.Min.Y+3 {
		top = r.Min.Y + 3
	}
	inner := image.Rect(r.Min.X+inset, top, r.Max.X-inset, top+lineH+2)
	defer op.Offset(inner.Min).Push(c.Gtx.Ops).Pop()
	defer clip.Rect(image.Rect(0, 0, inner.Dx(), inner.Dy())).Push(c.Gtx.Ops).Pop()
	if st.Editor.Text() == "" && hint != "" {
		c.Text(image.Rect(0, 0, inner.Dx(), inner.Dy()), hint, size, c.Th.Placeholder, AlignStart)
	}
	m := op.Record(c.Gtx.Ops)
	paint.ColorOp{Color: c.Th.InputText}.Add(c.Gtx.Ops)
	textMat := m.Stop()
	sm := op.Record(c.Gtx.Ops)
	paint.ColorOp{Color: c.Th.SelectionBg}.Add(c.Gtx.Ops)
	selMat := sm.Stop()
	st.Editor.Layout(c.Gtx, c.Fonts.Shaper, c.Fonts.Face(c.Metrics.FontName), size, textMat, selMat)
	register()
	return st.Editor.Text(), true
}

// TabItem is one tab in the header.
type TabItem struct {
	Title    string
	Icon     image.Image
	Closable bool
}

// TabBar draws the document tab strip and returns the clicked index, or -2 for
// a close click. -1 means no action.
type TabBarState struct {
	Tabs       []ButtonState
	Close      []ButtonState
	DragFrom   int
	DragX      int
	DragY      int
	DragActive bool
	DragOffX   int
	DragArea   int
	PressAt    image.Point
}

func (c *Context) TabBar(st *TabBarState, r image.Rectangle, tabs []TabItem, active int) int {
	Fill(c.Gtx.Ops, r, c.Th.Panel)
	// Inactive tabs sit on the strip's bottom rule; the active tab covers it.
	Fill(c.Gtx.Ops, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), c.Th.BorderHover)
	rects := make([]image.Rectangle, len(tabs))
	x := r.Min.X + 4
	for i, tab := range tabs {
		w := c.Fonts.Measure(c.Gtx, tab.Title, c.Metrics.BodySize, c.Metrics.FontName, 1<<20, AlignStart).X + 34
		if tab.Icon != nil {
			w += 24
		}
		if tab.Closable {
			w += 21
		}
		if w < 90 {
			w = 90
		}
		rects[i] = image.Rect(x, r.Min.Y+4, x+w, r.Max.Y)
		x += w + 2
	}
	for i := range rects {
		MarkRect("tab:"+strconv.Itoa(i), rects[i])
	}
	action := -1
	released, moved := false, false
	for i, tab := range tabs {
		if i >= len(st.Tabs) {
			st.Tabs = append(st.Tabs, ButtonState{})
		}
		tr := rects[i]
		info, register := st.Tabs[i].Area.Update(c.Gtx, tr, pointer.CursorPointer)
		at := tr.Min.Add(info.Position)
		if st.DragFrom < 0 && (info.Started || info.Pressed) {
			st.DragFrom, st.DragArea, st.DragActive, st.DragOffX = i, i, false, info.Position.X
			st.DragX, st.DragY, st.PressAt = at.X, at.Y, at
		}
		if st.DragFrom >= 0 && st.DragArea == i {
			if info.Dragging {
				moved = at.X != st.DragX || at.Y != st.DragY
				st.DragX, st.DragY = at.X, at.Y
				d := at.Sub(st.PressAt)
				st.DragActive = st.DragActive || d.X > 5 || d.X < -5 || d.Y > 5 || d.Y < -5
			}
			released = info.Released || !info.Pressed
		}
		dragged := st.DragActive && st.DragFrom == i
		col := c.Tab(tr, i == active || dragged, info.Hover)
		if i != active && !dragged {
			tr.Min.Y += 3
		}
		tx := tr.Min.X + 17
		if tab.Icon != nil {
			DrawIcon(c.Gtx.Ops, tab.Icon, image.Rect(tx, tr.Min.Y+3, tx+18, tr.Min.Y+21))
			tx += 24
		}
		h := c.Fonts.Measure(c.Gtx, tab.Title, c.Metrics.BodySize, c.Metrics.FontName, 1<<20, AlignStart).Y
		c.Text(image.Rect(tx, tr.Min.Y+(tr.Dy()-h)/2, tr.Max.X-20, tr.Max.Y), tab.Title, c.Metrics.BodySize, col, AlignStart)
		register()
		if tab.Closable {
			if i >= len(st.Close) {
				st.Close = append(st.Close, ButtonState{})
			}
			cr := image.Rect(tr.Max.X-30, tr.Min.Y+5, tr.Max.X-17, tr.Min.Y+23)
			ci, creg := st.Close[i].Area.Update(c.Gtx, cr, pointer.CursorPointer)
			if ci.Hover {
				Fill(c.Gtx.Ops, cr, theme.WithAlpha(hexColor(0xff3c3c), 0x2e))
			}
			c.TextMid(cr, "x", 20, color.NRGBA{R: 0x66, G: 0x66, B: 0x66, A: 0xff}, AlignCenter)
			creg()
			if ci.Clicked && !st.DragActive {
				action = -2 - i
			}
		}
		if info.Clicked && !st.DragActive && action == -1 {
			action = i
		}
	}
	if moved && st.DragActive && st.DragFrom >= 0 && st.DragFrom < len(tabs) && action == -1 {
		from, at := st.DragFrom, image.Pt(st.DragX, st.DragY)
		for j, tr := range rects {
			if j == from || !at.In(tr) {
				continue
			}
			before, to := at.X < tr.Min.X+tr.Dx()/2, j
			if before && j > from {
				to = j - 1
			} else if !before && j < from {
				to = j + 1
			}
			if to != from {
				action, st.DragFrom = -1000-from*100-to, to
			}
			break
		}
	}
	if released || st.DragArea >= len(tabs) {
		st.DragFrom, st.DragActive = -1, false
	}
	return action
}

// Tab paints an active tab, or a shorter inactive one, and returns its label color.
func (c *Context) Tab(r image.Rectangle, active, hover bool) color.NRGBA {
	if active {
		tabShape(c.Gtx.Ops, r, c.Th.TabActiveBg, c.Th.BorderHover)
		return c.Th.TabActiveText
	}
	body := image.Rect(r.Min.X, r.Min.Y+3, r.Max.X, r.Max.Y-1)
	tabShape(c.Gtx.Ops, body, theme.Mix(c.Th.Panel, color.NRGBA{A: 0xff}, 0.28), c.Th.BorderLight)
	if hover {
		tabShape(c.Gtx.Ops, body.Inset(1), c.Th.TabHoverBg, c.Th.TabHoverBg)
	}
	return c.Th.TabText
}

// tabShape paints a square tab with an edge along its top and sides.
func tabShape(ops *op.Ops, r image.Rectangle, fill, edge color.NRGBA) {
	Fill(ops, r, edge)
	Fill(ops, image.Rect(r.Min.X+1, r.Min.Y+1, r.Max.X-1, r.Max.Y), fill)
}

// WheelArea is a scroll-only overlay. Because it subscribes to scroll events
// but not pointer presses, it can be registered on top of a panel without
// stealing clicks from the controls underneath.
type WheelArea struct {
	scroll image.Point
}

// Update returns the accumulated scroll since the previous frame.
func (w *WheelArea) Update(gtx layout.Context, r image.Rectangle) image.Point {
	defer clip.Rect(r).Push(gtx.Ops).Pop()
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, w)
	got := false
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  w,
			Kinds:   pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 24, Max: 1 << 24},
			ScrollY: pointer.ScrollRange{Min: -1 << 24, Max: 1 << 24},
		})
		if !ok {
			break
		}
		if pe, ok := ev.(pointer.Event); ok {
			got = true
			w.scroll = w.scroll.Add(image.Pt(int(pe.Scroll.X), int(pe.Scroll.Y)))
		}
	}
	if got {
		// The offset is consumed after layout, so request another frame to
		// paint the newly revealed content.
		gtx.Execute(op.InvalidateCmd{})
	}
	out := w.scroll
	w.scroll = image.Point{}
	return out
}

// Scrollbar draws and interacts with a vertical scrollbar. Returns a new offset.
func (c *Context) Scrollbar(st *ButtonState, track image.Rectangle, offset, content, viewport int) int {
	return c.scrollbar(st, track, offset, content, viewport, false)
}

// ScrollbarH draws and interacts with a horizontal scrollbar.
func (c *Context) ScrollbarH(st *ButtonState, track image.Rectangle, offset, content, viewport int) int {
	return c.scrollbar(st, track, offset, content, viewport, true)
}

func (c *Context) scrollbar(st *ButtonState, track image.Rectangle, offset, content, viewport int, horizontal bool) int {
	Fill(c.Gtx.Ops, track, c.Th.ScrollTrack)
	if content <= viewport || viewport <= 0 {
		return offset
	}
	length := track.Dy()
	thick := track.Dx()
	if horizontal {
		length = track.Dx()
		thick = track.Dy()
	}
	th := max(20, viewport*viewport/content)
	maxOff := content - viewport
	pos := int(float64(length-th) * float64(offset) / float64(maxOff))
	var thumb image.Rectangle
	if horizontal {
		thumb = image.Rect(track.Min.X+pos, track.Min.Y+1, track.Min.X+pos+th, track.Min.Y+thick-1)
	} else {
		thumb = image.Rect(track.Min.X+1, track.Min.Y+pos, track.Max.X-1, track.Min.Y+pos+th)
	}
	info, register := st.Area.Update(c.Gtx, track, pointer.CursorPointer)
	if info.Dragging && length > th {
		delta := info.DragDelta.Y * maxOff / max(1, length-th)
		if horizontal {
			delta = info.DragDelta.X * maxOff / max(1, length-th)
		}
		offset += delta
	}
	if info.Clicked && !info.Position.In(thumb) {
		if horizontal {
			if info.Position.X < pos {
				offset -= viewport
			} else {
				offset += viewport
			}
		} else {
			if info.Position.Y < pos {
				offset -= viewport
			} else {
				offset += viewport
			}
		}
	}
	Fill(c.Gtx.Ops, thumb, c.Th.ScrollThumb)
	if info.Hover || info.Pressed {
		Fill(c.Gtx.Ops, thumb, theme.Mix(c.Th.ScrollThumb, c.Th.Text, 0.2))
	}
	register()
	if offset < 0 {
		offset = 0
	}
	if offset > maxOff {
		offset = maxOff
	}
	return offset
}

// Splitter draws a draggable splitter and returns the delta in pixels.
func (c *Context) Splitter(st *ButtonState, r image.Rectangle, vertical bool) int {
	Fill(c.Gtx.Ops, r, c.Th.Border)
	cursor := pointer.CursorColResize
	if !vertical {
		cursor = pointer.CursorRowResize
	}
	info, register := st.Area.Update(c.Gtx, r, cursor)
	if info.Hover || info.Dragging {
		Fill(c.Gtx.Ops, r, c.Th.BorderHover)
	}
	register()
	if info.Dragging {
		if vertical {
			return info.DragDelta.X
		}
		return info.DragDelta.Y
	}
	return 0
}

// MenuKind selects the Suite menu family. Scheme menus are the tall colour
// scheme list; tool menus are the compact dropdowns with checkbox rows.
type MenuKind int

const (
	MenuScheme MenuKind = iota
	MenuTool
)

// MenuItem is one entry in a popup menu.
type MenuItem struct {
	Label     string
	Shortcut  string
	Enabled   bool
	Checked   bool
	Separator bool
	Danger    bool
	Highlight bool
	Accent    bool
	Checkbox  bool
	Height    int
}

// ColorOp builds a deferred paint operation for the given colour.
func ColorOp(ops *op.Ops, col color.NRGBA) op.CallOp {
	m := op.Record(ops)
	paint.ColorOp{Color: theme.Map(col)}.Add(ops)
	return m.Stop()
}

// DrawMenu draws a popup menu at r and returns the clicked item or -1.
func (c *Context) DrawMenu(st *ButtonState, r image.Rectangle, items []MenuItem, kind MenuKind) int {
	MarkRect(st.Name+".menu", r)
	info, register := st.Area.Update(c.Gtx, r, pointer.CursorDefault)
	pos := info.Position.Add(r.Min)
	clicked := -1
	if kind == MenuScheme {
		shadow := image.Rect(r.Min.X-1, r.Min.Y+2, r.Max.X+1, r.Max.Y+5)
		Shadow(c.Gtx.Ops, shadow, c.Th)
		Fill(c.Gtx.Ops, r, c.Th.MenuBg)
		Fill(c.Gtx.Ops, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), c.Th.BorderLight)
		Fill(c.Gtx.Ops, image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), c.Th.BorderLight)
		Fill(c.Gtx.Ops, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), c.Th.Border)
		Fill(c.Gtx.Ops, image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), c.Th.Border)
		y := r.Min.Y + 1
		for i, it := range items {
			if it.Separator {
				Fill(c.Gtx.Ops, image.Rect(r.Min.X+1, y+4, r.Max.X-1, y+5), c.Th.BorderLight)
				y += 9
				continue
			}
			h := 35
			if it.Accent {
				h = 34
			}
			if it.Height > 0 {
				h = it.Height
			}
			ir := image.Rect(r.Min.X+1, y, r.Max.X-1, y+h)
			hover := pos.In(ir)
			col := c.Th.MenuText
			if it.Accent {
				col = c.Th.Accent
			}
			if it.Danger {
				col = c.Th.Error
			}
			if !it.Enabled {
				col = c.Th.TextFaint
			}
			if it.Checked || (hover && it.Enabled) {
				Fill(c.Gtx.Ops, ir, c.Th.MenuHover)
			}
			if !it.Accent {
				Fill(c.Gtx.Ops, image.Rect(ir.Min.X, ir.Max.Y-1, ir.Max.X, ir.Max.Y), c.Th.Border)
			}
			th := c.Fonts.Measure(c.Gtx, it.Label, c.Metrics.BodySize, c.Metrics.FontName, 1<<20, AlignStart).Y
			ty := ir.Min.Y + (ir.Dy()-th)/2
			c.Text(image.Rect(ir.Min.X+8, ty, ir.Max.X-8, ty+th+2), it.Label, c.Metrics.BodySize, col, AlignStart)
			if hover && it.Enabled && info.Clicked {
				clicked = i
			}
			y += h
		}
		register()
		return clicked
	}

	border := c.Th.BorderHover
	fillRounded(c.Gtx.Ops, r, 4, border)
	inner := image.Rect(r.Min.X+1, r.Min.Y+1, r.Max.X-1, r.Max.Y-1)
	fillRounded(c.Gtx.Ops, inner, 3, c.Th.MenuBg)
	y := r.Min.Y + 5
	for i, it := range items {
		if it.Separator {
			Fill(c.Gtx.Ops, image.Rect(r.Min.X+7, y+3, r.Max.X-7, y+5), c.Th.BorderLight)
			y += 8
			continue
		}
		h := 26
		if it.Height > 0 {
			h = it.Height
		}
		ir := image.Rect(r.Min.X+1, y, r.Max.X-1, y+h)
		hover := pos.In(ir)
		if hover && it.Enabled {
			Fill(c.Gtx.Ops, ir, c.Th.MenuHover)
		}
		col := c.Th.MenuText
		if it.Danger {
			col = c.Th.Error
		}
		if !it.Enabled {
			col = c.Th.TextFaint
		}
		textX := ir.Min.X + 10
		if it.Checkbox {
			box := image.Rect(ir.Min.X+10, ir.Min.Y+(h-13)/2, ir.Min.X+23, ir.Min.Y+(h-13)/2+13)
			if it.Checked {
				fillRounded(c.Gtx.Ops, box, 2, hexColor(0x0075ff))
				CheckMark(c.Gtx.Ops, box, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
			} else {
				fillRounded(c.Gtx.Ops, box, 2, c.Th.InputBg)
				strokeRounded(c.Gtx.Ops, box, 2, 1, c.Th.BorderHover, c.Th.InputBg)
			}
			textX = box.Max.X + 6
		}
		th := c.Fonts.Measure(c.Gtx, it.Label, c.Metrics.BodySize, c.Metrics.FontName, 1<<20, AlignStart).Y
		ty := ir.Min.Y + (ir.Dy()-th)/2
		c.Text(image.Rect(textX, ty, ir.Max.X-8, ty+th+2), it.Label, c.Metrics.BodySize, col, AlignStart)
		if it.Shortcut != "" {
			c.Text(image.Rect(ir.Min.X, ty, ir.Max.X-10, ty+th+2), it.Shortcut, c.Metrics.SmallSize, c.Th.TextFaint, AlignEnd)
		}
		if hover && it.Enabled && info.Clicked {
			clicked = i
		}
		y += h
	}
	register()
	return clicked
}

func fillRounded(ops *op.Ops, r image.Rectangle, radius int, col color.NRGBA) {
	defer clip.RRect{Rect: r, NW: radius, NE: radius, SE: radius, SW: radius}.Push(ops).Pop()
	paint.ColorOp{Color: theme.Map(col)}.Add(ops)
	paint.PaintOp{}.Add(ops)
}

func strokeRounded(ops *op.Ops, r image.Rectangle, radius, width int, col, bg color.NRGBA) {
	fillRounded(ops, r, radius, col)
	inner := image.Rect(r.Min.X+width, r.Min.Y+width, r.Max.X-width, r.Max.Y-width)
	fillRounded(ops, inner, max(0, radius-width), bg)
}

func CheckMark(ops *op.Ops, box image.Rectangle, col color.NRGBA) {
	var p clip.Path
	p.Begin(ops)
	x := float32(box.Min.X)
	y := float32(box.Min.Y)
	p.MoveTo(f32.Pt(x+3, y+6.5))
	p.LineTo(f32.Pt(x+5.5, y+9))
	p.LineTo(f32.Pt(x+10, y+4))
	spec := p.End()
	defer clip.Stroke{Path: spec, Width: 1.6}.Op().Push(ops).Pop()
	paint.ColorOp{Color: col}.Add(ops)
	paint.PaintOp{}.Add(ops)
}

// Shadow draws a cheap drop shadow around r.
func Shadow(ops *op.Ops, r image.Rectangle, th *theme.Palette) {
	for i := 1; i <= 4; i++ {
		col := color.NRGBA{A: uint8(28 - i*5)}
		Fill(ops, image.Rect(r.Min.X-i, r.Max.Y, r.Max.X+i, r.Max.Y+i), col)
		Fill(ops, image.Rect(r.Max.X, r.Min.Y+i, r.Max.X+i, r.Max.Y+i), col)
	}
}
