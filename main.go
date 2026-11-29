package main

import (
	"log"
	"os"
	"runtime/debug"
	"time"

	gioapp "gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/x/explorer"

	suiteapp "github.com/MorenoLand/GScript.Suite2/app"
)

func main() {
	if bridgeRequested() {
		return
	}
	debug.SetGCPercent(40)
	time.AfterFunc(3*time.Second, debug.FreeOSMemory)
	go func() {
		w := new(gioapp.Window)
		w.Option(
			gioapp.Title("GSuite"),
			gioapp.Size(1280, 800),
			gioapp.MinSize(900, 600),
			gioapp.Decorated(false),
		)
		a := suiteapp.New(w)
		ex := explorer.NewExplorer(w)
		a.SetExplorer(ex)
		setupDragDrop(a)
		for _, path := range os.Args[1:] {
			if err := a.OpenPath(path); err != nil {
				log.Println(err)
			}
		}
		startMCP(a)
		go func() {
			t := time.NewTicker(16 * time.Millisecond)
			defer t.Stop()
			for range t.C {
				if a.ShouldAnimate() {
					w.Invalidate()
				}
			}
		}()
		var ops op.Ops
		for {
			e := w.Event()
			ex.ListenEvents(e)
			switch e := e.(type) {
			case gioapp.DestroyEvent:
				if e.Err != nil {
					log.Println(e.Err)
				}
				a.Lock()
				a.SaveSession()
				a.Unlock()
				stopMCP(a)
				os.Exit(0)
			case gioapp.FrameEvent:
				a.Lock()
				gtx := gioapp.NewContext(&ops, e)
				a.Layout(gtx)
				presented := time.Now()
				e.Frame(gtx.Ops)
				a.RecordPresent(time.Since(presented))
				a.Unlock()
			default:
				// Gio only paints when asked. Input events (including wheel
				// scrolling) must trigger a frame so the new state reaches the
				// screen; this replaces the old always-on 50ms invalidation
				// loop, which saturated the renderer on static screens.
				w.Invalidate()
			}
		}
	}()
	gioapp.Main()
}

var _ = unit.Sp(0)
