package app

import (
	"errors"
	"testing"
)

func TestUpdateCheck(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	d := &updateDialog{checking: true}
	a.update = d
	a.finishUpdateCheck(d, appVersion(), nil)
	if d.problem != "You're up to date!" || d.version != "" {
		t.Fatalf("current %+v", d)
	}
	a.finishUpdateCheck(d, "", errors.New("offline"))
	if d.problem != "Update check failed: offline" {
		t.Fatalf("error %+v", d)
	}
	a.finishUpdateCheck(d, "99.0.0", nil)
	h.frame()
	renderTo(t, a, "update-dialog")
	if d.version != "99.0.0" {
		t.Fatalf("newer %+v", d)
	}
	a.update, a.skipUpdate = nil, "99.0.0"
	a.finishUpdateCheck(nil, "99.0.0", nil)
	if a.update != nil {
		t.Fatal("skipped version offered")
	}
	a.finishUpdateCheck(nil, "99.0.1", nil)
	if a.update == nil {
		t.Fatal("newer version not offered")
	}
}
