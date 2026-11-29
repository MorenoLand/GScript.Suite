//go:build !js

package app

import (
	"strings"
	"testing"
)

func TestUpdaterSetup(t *testing.T) {
	a := New(nil)
	u, err := a.releaseUpdater()
	if err != nil || u.CurrentVersion() != appVersion() || appVersion() == "" {
		t.Fatalf("updater %v", err)
	}
	if !strings.Contains(string(updaterPublicKey), "PUBLIC KEY") {
		t.Fatal("missing release key")
	}
	d := &updateDialog{version: "99.0.0"}
	a.update = d
	a.docs[a.active].Level.Dirty = true
	a.startInstall(d)
	if d.installing || d.problem != "Save your open files before updating." {
		t.Fatalf("unsaved files not protected %+v", d)
	}
}
