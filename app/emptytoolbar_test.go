package app

import "testing"

func TestEmptyStateKeepsToolbar(t *testing.T) {
	changed := 0
	for _, x := range []int{25, 63, 100, 138, 176, 214, 316, 367, 405, 456, 494} {
		a := New(nil)
		for len(a.docs) > 0 {
			a.closeDoc(0)
		}
		h := newSmokeHarness(t, a)
		h.frame()
		h.frame()
		h.click(x, 57)
		h.frame()
		h.frame()
		if a.menu != "" || a.showOpen || a.showDefaults || a.showSettings || len(a.docs) > 0 {
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("no toolbar button responded")
	}
}
