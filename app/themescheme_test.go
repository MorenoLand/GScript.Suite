package app

import (
	"strings"
	"testing"
)

func TestColorSchemesRecolorChrome(t *testing.T) {
	a := New(nil)
	defer a.setCodeScheme("Default")
	for _, name := range []string{"Dracula", "Light Style"} {
		a.setCodeScheme(name)
		if a.theme.Name != name || a.settingsSnapshot().Theme != name {
			t.Fatalf("scheme not applied: %s %s", a.theme.Name, name)
		}
		renderToSize(t, a, "theme-"+strings.ReplaceAll(name, " ", "-"), 1200, 800)
	}
	a.setCodeScheme("Default")
	if a.theme.Name != "Default" || iconWhite.R != 0xff {
		t.Fatalf("default not restored: %s %v", a.theme.Name, iconWhite)
	}
}
