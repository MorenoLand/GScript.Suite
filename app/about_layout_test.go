package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func aboutRects(t *testing.T) (image.Rectangle, image.Rectangle, image.Rectangle) {
	t.Helper()
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	return get("about.box"), get("about.content"), get("about.close")
}

func TestAboutDialogMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.showAbout = true
	renderToSize(t, a, "about-1000x700", 1000, 700)
	box, content, closeR := aboutRects(t)
	if box.Dx() != 600 || box.Dy() != 420 {
		t.Fatalf("about box %v", box)
	}
	if content.Min.Sub(box.Min) != image.Pt(2, 42) || content.Max.X != box.Max.X-2 || box.Max.Y-content.Max.Y != 57 {
		t.Fatalf("about content %v box %v", content, box)
	}
	if closeR.Dx() != 66 || closeR.Dy() != 30 || box.Max.X-closeR.Max.X != 18 || box.Max.Y-closeR.Max.Y != 14 {
		t.Fatalf("about close %v box %v", closeR, box)
	}
}

func TestAboutDialogResponsive(t *testing.T) {
	a := New(nil)
	a.showAbout = true
	renderToSize(t, a, "about-575x736", 575, 736)
	box, content, closeR := aboutRects(t)
	if box.Dx() != 529 || box.Dy() != 420 {
		t.Fatalf("responsive about box %v want 529x420", box)
	}
	if content.Max.X != box.Max.X-2 || content.Min.Y != box.Min.Y+42 {
		t.Fatalf("responsive content %v box %v", content, box)
	}
	if box.Max.X-closeR.Max.X != 18 {
		t.Fatalf("responsive close %v box %v", closeR, box)
	}
}

func TestAboutBodyMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.showAbout = true
	renderToSize(t, a, "about-body-575x736", 575, 736)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	content := get("about.content")
	p1, p2 := get("about.p1"), get("about.p2")
	rule, credits, credit0 := get("about.rule"), get("about.credits"), get("about.credit:0")
	if p1.Min.Y != content.Min.Y+20 || p1.Dy() != 38 {
		t.Fatalf("p1 %v content %v", p1, content)
	}
	if p2.Min.Y != p1.Max.Y+12 {
		t.Fatalf("p2 %v p1 %v", p2, p1)
	}
	if rule.Min.Y != p2.Max.Y+12 {
		t.Fatalf("rule %v p2 %v", rule, p2)
	}
	if credits.Min.Y != rule.Min.Y+16 {
		t.Fatalf("credits %v rule %v", credits, rule)
	}
	if credit0.Min.Y != credits.Min.Y+17 {
		t.Fatalf("first credit %v credits %v", credit0, credits)
	}
}

func TestChangelogFrameMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.showAbout = true
	a.aboutTab = 1
	renderToSize(t, a, "changelog-575x736", 575, 736)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	content, frame := get("about.content"), get("changelog.frame")
	if frame.Min.X != content.Min.X+20 || frame.Max.X != content.Max.X-30 {
		t.Fatalf("changelog frame %v content %v", frame, content)
	}
	if frame.Dx() != content.Dx()-50 {
		t.Fatalf("changelog width %d want %d", frame.Dx(), content.Dx()-50)
	}
}
