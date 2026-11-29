package app

import "testing"

func TestLevelVoidColorDefaultBlack(t *testing.T) {
	a := New(nil)
	if a.voidColor.R != 0 || a.voidColor.G != 0 || a.voidColor.B != 0 || a.voidColor.A != 255 {
		t.Fatalf("void colour = %#v, want opaque black", a.voidColor)
	}
}
