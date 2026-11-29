package app

import (
	"testing"
)

func TestRenderDefaultTheme(t *testing.T) {
	a := New(nil)
	renderTo(t, a, "render-default")
	if a.themeName != "Default" {
		t.Fatalf("theme %s", a.themeName)
	}
}
