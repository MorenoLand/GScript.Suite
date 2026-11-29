package ui

import (
	"image"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// PointerArea is a low-level interactive region. It supports hover, primary
// and secondary clicks, dragging and scroll deltas.
type PointerArea struct {
	hover    bool
	pressed  bool
	pressPos image.Point

	clicked      bool
	rightClick   bool
	released     bool
	dragging     bool
	panPressed   bool
	panDragging  bool
	panReleased  bool
	panStarted   bool
	panButton    pointer.Buttons
	double       bool
	lastClick    time.Time
	lastClickPos image.Point
	scroll       image.Point
	moved        image.Point
	lastPos      image.Point
	dragStart    image.Point
	ctrl         bool
	shift        bool
	alt          bool
	button       pointer.Buttons
	started      bool
	scrollSteps  int
	scrollAt     image.Point
}

// ClickInfo reports the pointer transitions produced by Update.
type ClickInfo struct {
	Clicked     bool
	RightClick  bool
	Double      bool
	Pressed     bool
	Released    bool
	Started     bool
	Hover       bool
	Dragging    bool
	Panning     bool
	PanStarted  bool
	PanReleased bool
	DragDelta   image.Point
	Scroll      image.Point
	Position    image.Point
	Ctrl        bool
	Shift       bool
	Alt         bool
	Button      pointer.Buttons
	Origin      image.Point
	ScrollSteps int
	ScrollAt    image.Point
}

// Update processes pointer events for the area r. The clip is installed for the
// duration of Update only; draw the widget inside fn via Draw.
func (p *PointerArea) Update(gtx layout.Context, r image.Rectangle, cursor pointer.Cursor) (ClickInfo, func()) {
	draw := func() {
		defer clip.Rect(r).Push(gtx.Ops).Pop()
		if cursor != pointer.CursorDefault {
			cursor.Add(gtx.Ops)
		}
		event.Op(gtx.Ops, p)
	}
	draw()
	gotEvent := false
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  p,
			Kinds:   pointer.Enter | pointer.Leave | pointer.Press | pointer.Release | pointer.Cancel | pointer.Move | pointer.Drag | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 24, Max: 1 << 24},
			ScrollY: pointer.ScrollRange{Min: -1 << 24, Max: 1 << 24},
		})
		if !ok {
			break
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		gotEvent = true
		p.ctrl = pe.Modifiers&key.ModCtrl != 0 || pe.Modifiers&key.ModShortcut != 0
		p.shift = pe.Modifiers&key.ModShift != 0
		p.alt = pe.Modifiers&key.ModAlt != 0
		switch pe.Kind {
		case pointer.Enter:
			p.hover = true
			p.lastPos = image.Pt(int(pe.Position.X), int(pe.Position.Y))
		case pointer.Leave:
			p.hover = false
		case pointer.Press:
			p.lastPos = image.Pt(int(pe.Position.X), int(pe.Position.Y))
			p.button = pe.Buttons
			if pe.Buttons == pointer.ButtonPrimary {
				p.started = true
				if !p.lastClick.IsZero() && gtx.Now.Sub(p.lastClick) < 450*time.Millisecond {
					d := p.lastPos.Sub(p.lastClickPos)
					if d.X*d.X+d.Y*d.Y < 64 {
						p.double = true
					}
				}
				p.lastClick = gtx.Now
				p.lastClickPos = p.lastPos
				p.pressed = true
				p.pressPos = p.lastPos
				p.dragStart = p.lastPos
			} else if pe.Buttons == pointer.ButtonSecondary || pe.Buttons == pointer.ButtonTertiary {
				p.panPressed = true
				p.panStarted = true
				p.panButton = pe.Buttons
				p.lastPos = image.Pt(int(pe.Position.X), int(pe.Position.Y))
				p.dragStart = p.lastPos
				if pe.Buttons == pointer.ButtonSecondary {
					p.rightClick = true
				}
			} else if p.pressed && pe.Buttons&pointer.ButtonSecondary != 0 {
				p.rightClick = true
			}
		case pointer.Release:
			if p.pressed {
				p.released = true
				p.clicked = true
				p.pressed = false
				p.dragging = false
			}
			if p.panPressed {
				p.panReleased = true
				p.panPressed = false
				p.panDragging = false
			}
		case pointer.Cancel:
			p.pressed = false
			p.dragging = false
			p.panPressed = false
			p.panDragging = false
		case pointer.Move:
			p.lastPos = image.Pt(int(pe.Position.X), int(pe.Position.Y))
		case pointer.Drag:
			pos := image.Pt(int(pe.Position.X), int(pe.Position.Y))
			if p.pressed {
				p.dragging = true
			}
			if p.panPressed {
				p.panDragging = true
			}
			p.moved = pos.Sub(p.lastPos)
			p.lastPos = pos
		case pointer.Scroll:
			p.scroll.X += int(pe.Scroll.X)
			p.scroll.Y += int(pe.Scroll.Y)
			p.scrollAt = image.Pt(int(pe.Position.X), int(pe.Position.Y))
			if pe.Scroll.Y > 0 {
				p.scrollSteps++
			} else if pe.Scroll.Y < 0 {
				p.scrollSteps--
			}
		}
	}
	info := ClickInfo{
		Origin:      p.dragStart.Sub(r.Min),
		ScrollSteps: p.scrollSteps,
		ScrollAt:    p.scrollAt.Sub(r.Min),
		Clicked:     p.clicked,
		RightClick:  p.rightClick,
		Double:      p.double,
		Pressed:     p.pressed,
		Released:    p.released,
		Started:     p.started,
		Hover:       p.hover,
		Dragging:    p.dragging,
		Panning:     p.panDragging,
		PanStarted:  p.panStarted,
		PanReleased: p.panReleased,
		DragDelta:   p.moved,
		Scroll:      p.scroll,
		Position:    p.lastPos.Sub(r.Min),
		Ctrl:        p.ctrl,
		Shift:       p.shift,
		Alt:         p.alt,
		Button:      p.button,
	}
	// Drag and scroll deltas are per-frame.
	p.clicked = false
	p.rightClick = false
	p.released = false
	p.double = false
	p.started = false
	p.panStarted = false
	p.panReleased = false
	p.moved = image.Point{}
	p.scroll = image.Point{}
	p.scrollSteps = 0
	if gotEvent {
		gtx.Execute(op.InvalidateCmd{})
	}
	return info, draw
}

// UpdateRelease reports a pointer release over r without requiring a matching
// press, for drag-and-drop drop targets created after the press.
func (p *PointerArea) UpdateRelease(gtx layout.Context, r image.Rectangle) (image.Point, bool, func()) {
	draw := func() {
		defer clip.Rect(r).Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, p)
	}
	draw()
	pos := image.Pt(-1, -1)
	released := false
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target: p,
			Kinds:  pointer.Enter | pointer.Leave | pointer.Move | pointer.Release | pointer.Drag | pointer.Cancel,
		})
		if !ok {
			break
		}
		if pe, ok := ev.(pointer.Event); ok {
			pos = image.Pt(int(pe.Position.X), int(pe.Position.Y)).Add(r.Min)
			if pe.Kind == pointer.Release {
				released = true
			}
		}
	}
	return pos, released, draw
}

// UpdateScrollAt is UpdateScroll with the pointer position (absolute) and the
// accumulated wheel delta.
func (p *PointerArea) UpdateScrollAt(gtx layout.Context, r image.Rectangle) (int, image.Point, func()) {
	draw := func() {
		defer clip.Rect(r).Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, p)
	}
	draw()
	total := 0
	pos := image.Pt(-1, -1)
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  p,
			Kinds:   pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 24, Max: 1 << 24},
			ScrollY: pointer.ScrollRange{Min: -1 << 24, Max: 1 << 24},
		})
		if !ok {
			break
		}
		if pe, ok := ev.(pointer.Event); ok {
			total += int(pe.Scroll.Y)
			pos = image.Pt(int(pe.Position.X), int(pe.Position.Y)).Add(r.Min)
		}
	}
	return total, pos, draw
}

// UpdateScroll registers a scroll-only handler. It is drawn above item rows so
// wheel scrolling still works when a child row area covers the pointer.
func (p *PointerArea) UpdateScroll(gtx layout.Context, r image.Rectangle) (int, func()) {
	draw := func() {
		defer clip.Rect(r).Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, p)
	}
	draw()
	total := 0
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  p,
			Kinds:   pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 24, Max: 1 << 24},
			ScrollY: pointer.ScrollRange{Min: -1 << 24, Max: 1 << 24},
		})
		if !ok {
			break
		}
		if pe, ok := ev.(pointer.Event); ok {
			total += int(pe.Scroll.Y)
		}
	}
	return total, draw
}

// LastPos is the latest pointer position seen by the area, in window coordinates.
func (p *PointerArea) LastPos() image.Point { return p.lastPos }

// Reset discards transient state (used when a widget disappears).
func (p *PointerArea) Reset() { *p = PointerArea{} }

// ScrollState is a vertical scroll offset with clamping.
type ScrollState struct {
	Offset int
}

// Clamp ensures the offset is within [0, max].
func (s *ScrollState) Clamp(max int) {
	if max < 0 {
		max = 0
	}
	if s.Offset > max {
		s.Offset = max
	}
	if s.Offset < 0 {
		s.Offset = 0
	}
}

// Apply adds a scroll delta in pixels. delta > 0 scrolls up (content moves
// down) to match Gio's wheel convention.
func (s *ScrollState) Apply(delta int, max int) {
	s.Offset -= delta
	s.Clamp(max)
}
