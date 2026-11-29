package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestScriptReference(t *testing.T) {
	list, err := parseReference([]byte(`{"findimg":{"name":"findimg","params":["int"],"returns":"object","scope":"clientside","description":"Retrieves a handle to a showimg"},"showimg":{"name":"showimg","params":["index","image","x","y"],"returns":"void","scope":"clientside","description":"Creates an image at the given position.","example":"showimg(200, \"fire.gif\", player.x + 0.5, player.y - 1.5);\nwith (findimg(200)) {\n  x = player.x + 0.5;\n}"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := searchReference(list, "showimg"); len(got) != 2 || got[0].signature() != "showimg(index, image, x, y)" {
		t.Fatalf("search %v", got)
	}
	a := New(nil)
	a.ref.api, a.ref.seen = list, "showimg"
	a.openReference()
	h := newSmokeHarness(t, a)
	h.frame()
	if a.ref.detail != refShowFunction || len(a.ref.rows) != 3 {
		t.Fatalf("detail %d rows %d", a.ref.detail, len(a.ref.rows))
	}
	renderTo(t, a, "reference-function")
	row, ok := ui.DebugRects()["ref.row:2"]
	if !ok {
		t.Fatal("row not drawn")
	}
	h.click((row[0]+row[2])/2, (row[1]+row[3])/2)
	h.frame()
	if a.ref.function.Name != "findimg" {
		t.Fatalf("picked %q", a.ref.function.Name)
	}
	if err := os.MkdirAll("../build", 0o755); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp("../build", "reference")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "weapon.txt"), []byte("function onCreated() {\n  showimg(200, \"fire.gif\", 1, 2);\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.scriptFolders, a.ref.folderSearch = []string{dir, filepath.Join(dir, "missing")}, true
	a.runReferenceSearch()
	for deadline := time.Now().Add(5 * time.Second); len(a.ref.rows) < 3 && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		a.processUIQueue()
	}
	if len(a.ref.rows) != 3 || a.ref.rows[1].kind != refRowError || a.ref.rows[2].kind != refRowMatch || a.ref.rows[2].match.Line != 2 {
		t.Fatalf("folder rows %+v", a.ref.rows)
	}
	a.showReferenceFile(a.ref.rows[2].match)
	for deadline := time.Now().Add(5 * time.Second); a.ref.code.Text() == "Loading..." && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		a.processUIQueue()
	}
	renderTo(t, a, "reference-file")
	a.showReferenceFolders()
	renderTo(t, a, "reference-folders")
}
