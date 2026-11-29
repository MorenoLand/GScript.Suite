package app

import (
	"image"
	"image/png"
	"os"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestRenderCodeEditor(t *testing.T) {
	ed := newScriptEditor("function onCreated() {\n  if (playerenters) {\n    message(\"Hello\");\n  }\n}\n")
	w, err := headless.NewWindow(600, 300)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Release()
	var img *image.RGBA
	for frame := 0; frame < 3; frame++ {
		var ops op.Ops
		gtx := layout.Context{
			Ops:         &ops,
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(600, 300)),
			Now:         time.Now(),
		}
		ed.Layout(gtx, ui.FontsDefault().Shaper)
		if err := w.Frame(&ops); err != nil {
			t.Fatal(err)
		}
		img = image.NewRGBA(image.Rect(0, 0, 600, 300))
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
	}
	f, _ := os.Create("../build/render-editor.png")
	if f != nil {
		_ = png.Encode(f, img)
		f.Close()
	}
}
