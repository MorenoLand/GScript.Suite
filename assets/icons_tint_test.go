package assets

import (
	"image/color"
	"testing"
)

func TestIconTintedRender(t *testing.T) {
	col := color.NRGBA{R: 224, G: 224, B: 224, A: 255}
	for _, name := range []string{"file", "folder-open", "book", "save", "save-as", "save-all", "folder", "palette", "times", "recycle", "gear", "circle-info", "layer-group", "npc-export", "code", "screwdriver-wrench", "camera", "object-group", "eye", "magnet", "th", "crosshairs", "search", "minus", "plus", "user", "undo", "redo", "scissors", "copy", "paste", "trash", "link", "link-plus", "sign", "sign-plus", "pencil", "eraser", "fill", "mouse-pointer", "chevron-up", "chevron-down", "eye-low-vision", "sync", "list"} {
		img := IconTinted(name, 32, col)
		if img == nil {
			t.Fatalf("icon %s tinted nil", name)
		}
	}
	for _, name := range []string{"icons/particleemu.png", "icons/levelgen.png", "icons/gmapgen.png"} {
		if _, err := Image(name); err != nil {
			t.Fatalf("bitmap icon %s missing: %v", name, err)
		}
	}
}
