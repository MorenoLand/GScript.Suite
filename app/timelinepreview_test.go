package app

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestTimelinePreviewsSetting(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		on   bool
		card int
	}{{true, 110}, {false, 34}} {
		a.timelinePreviews = c.on
		renderTo(t, a, "gani-timeline")
		if got := ui.DebugRects()["ganiFrameCard:0"]; got[3]-got[1] != c.card && got[3] != c.card {
			t.Fatalf("previews %v card rect %v", c.on, got)
		}
	}
}
