package app

import (
	"fmt"
	"image"
	"image/color"
	"runtime"
	"time"

	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

type perfSample struct {
	at                     time.Time
	update, draw, interval float64
	presented              bool
}

type perfState struct {
	open      bool
	toggled   time.Time
	samples   []perfSample
	pos, grab image.Point
	dragging  bool
	mem       runtime.MemStats
	memAt     time.Time
}

func (a *App) togglePerfOverlay() {
	if time.Since(a.perf.toggled) < 200*time.Millisecond {
		return
	}
	a.perf.open, a.perf.toggled, a.perf.samples = !a.perf.open, time.Now(), a.perf.samples[:0]
	if a.perf.pos == (image.Point{}) {
		a.perf.pos = image.Pt(10, 90)
	}
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (p *perfState) record(start time.Time, update float64) {
	if !p.open {
		return
	}
	s := perfSample{at: start, update: update}
	if n := len(p.samples); n > 0 {
		s.interval = float64(start.Sub(p.samples[n-1].at).Microseconds()) / 1000
	}
	p.samples = append(p.samples, s)
	for len(p.samples) > 1 && (len(p.samples) > 900 || start.Sub(p.samples[0].at) > 5*time.Second) {
		p.samples = p.samples[1:]
	}
}

// RecordPresent stores how long the last frame took to submit to the screen.
func (a *App) RecordPresent(d time.Duration) {
	if n := len(a.perf.samples); a.perf.open && n > 0 {
		a.perf.samples[n-1].draw, a.perf.samples[n-1].presented = float64(d.Microseconds())/1000, true
	}
}

func (p *perfState) rows(now time.Time) []string {
	var ticks, frames, count int
	var last perfSample
	var sum, worst perfSample
	for _, s := range p.samples {
		if now.Sub(s.at) <= time.Second {
			ticks++
			if s.presented {
				frames++
			}
		}
		count++
		sum.update, sum.draw, sum.interval = sum.update+s.update, sum.draw+s.draw, sum.interval+s.interval
		worst.update, worst.draw, worst.interval = max(worst.update, s.update), max(worst.draw, s.draw), max(worst.interval, s.interval)
		last = s
	}
	n := float64(max(1, count))
	low := 0.0
	if worst.interval > 0 {
		low = 1000 / worst.interval
	}
	return []string{
		fmt.Sprintf("FPS / TPS: %d / %d", frames, ticks),
		fmt.Sprintf("UPDATE ms: %.2f  avg %.2f  worst %.2f", last.update, sum.update/n, worst.update),
		fmt.Sprintf("DRAW ms: %.2f  avg %.2f  worst %.2f", last.draw, sum.draw/n, worst.draw),
		fmt.Sprintf("FRAME ms: %.2f  avg %.2f  worst %.2f", last.interval, sum.interval/max(1, n-1), worst.interval),
		fmt.Sprintf("LOWEST FPS (5s): %.1f", low),
		fmt.Sprintf("HEAP: %.1f MB  SYS: %.1f MB", float64(p.mem.HeapAlloc)/(1<<20), float64(p.mem.Sys)/(1<<20)),
		fmt.Sprintf("GC: %d  last pause %.2f ms", p.mem.NumGC, float64(p.mem.PauseNs[(p.mem.NumGC+255)%256])/1e6),
		fmt.Sprintf("GOROUTINES: %d", runtime.NumGoroutine()),
	}
}

func (a *App) drawPerfOverlay(c *ui.Context, window image.Rectangle) {
	p := &a.perf
	if !p.open {
		return
	}
	c.Gtx.Execute(op.InvalidateCmd{})
	if p.memAt.IsZero() || time.Since(p.memAt) > 500*time.Millisecond {
		p.memAt = time.Now()
		runtime.ReadMemStats(&p.mem)
	}
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	rows := p.rows(time.Now())
	rows = append(rows, fmt.Sprintf("WINDOW: %dx%d  %s/%s", window.Dx(), window.Dy(), runtime.GOOS, runtime.GOARCH))
	size := image.Pt(dp(340), dp(24+8+len(rows)*20+56))
	p.pos.X, p.pos.Y = clamp(p.pos.X, 0, max(0, window.Dx()-size.X)), clamp(p.pos.Y, 0, max(0, window.Dy()-size.Y))
	panel := image.Rectangle{Min: p.pos, Max: p.pos.Add(size)}
	ui.MarkRect("perf.panel", panel)
	_, block := a.area("perfPanel").Update(c.Gtx, panel, pointer.CursorDefault)
	block()
	ui.Fill(c.Ops(), panel, color.NRGBA{R: 8, G: 12, B: 18, A: 252})
	header := image.Rect(panel.Min.X, panel.Min.Y, panel.Max.X, panel.Min.Y+dp(24))
	ui.Fill(c.Ops(), header, color.NRGBA{R: 28, G: 76, B: 116, A: 255})
	ui.Stroke(c.Ops(), panel, 1, color.NRGBA{R: 98, G: 154, B: 190, A: 255})
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	c.TextMid(image.Rect(header.Min.X+dp(10), header.Min.Y, header.Max.X, header.Max.Y), "Debug", 14, white, ui.AlignStart)
	info, drag := a.area("perfHeader").Update(c.Gtx, header, pointer.CursorGrab)
	drag()
	if info.Started {
		p.dragging, p.grab = true, info.Position
	}
	if p.dragging && info.Dragging {
		p.pos = p.pos.Add(info.Position.Sub(p.grab))
	}
	if info.Released {
		p.dragging = false
	}
	if c.Button(a.bs("perfClose"), image.Rect(header.Max.X-dp(24), header.Min.Y+dp(2), header.Max.X-dp(4), header.Max.Y-dp(2)), "×", ui.ButtonOptions{Kind: ui.ButtonFlat}) {
		p.open = false
	}
	y := header.Max.Y + dp(4)
	for _, row := range rows {
		c.TextMid(image.Rect(panel.Min.X+dp(10), y, panel.Max.X-dp(4), y+dp(20)), row, 12, white, ui.AlignStart)
		y += dp(20)
	}
	graph := image.Rect(panel.Min.X+dp(10), y+dp(6), panel.Max.X-dp(10), panel.Max.Y-dp(6))
	ui.Fill(c.Ops(), graph, color.NRGBA{A: 160})
	for i := range min(len(p.samples), graph.Dx()) {
		s := p.samples[len(p.samples)-1-i]
		cost := s.update + s.draw
		col := color.NRGBA{R: 80, G: 220, B: 120, A: 255}
		if cost > 16.7 {
			col = color.NRGBA{R: 240, G: 90, B: 70, A: 255}
		}
		h := clamp(int(cost/33.4*float64(graph.Dy())), 1, graph.Dy())
		ui.Fill(c.Ops(), image.Rect(graph.Max.X-1-i, graph.Max.Y-h, graph.Max.X-i, graph.Max.Y), col)
	}
	ui.Fill(c.Ops(), image.Rect(graph.Min.X, graph.Min.Y+graph.Dy()/2, graph.Max.X, graph.Min.Y+graph.Dy()/2+1), color.NRGBA{R: 255, G: 255, B: 255, A: 80})
}
