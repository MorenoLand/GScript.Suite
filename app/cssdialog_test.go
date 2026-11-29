package app

import (
	"strings"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestCSSDialogExample(t *testing.T) {
	data, err := assets.Read(exampleThemeFile)
	if err != nil || strings.Contains(strings.ToUpper(string(data)), "GRAALSUITE") || !strings.Contains(string(data), "GSuite") {
		t.Fatalf("example header %v", err)
	}
	a := New(nil)
	a.openCSSDialog()
	a.cssEditor.SetText(string(data))
	renderTo(t, a, "css-dialog")
	if a.cssHighlighted != a.cssEditor.Text() {
		t.Fatal("tokens not refreshed")
	}
}
