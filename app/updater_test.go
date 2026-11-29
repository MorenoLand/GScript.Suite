//go:build !js

package app

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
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

func TestUpdaterVersionOrder(t *testing.T) {
	for _, pair := range [][2]string{{"1.0.1", "1.0.0"}, {"1.0.11", "1.0.1"}, {"1.0.12", "1.0.11"}, {"1.0.2", "1.0.12"}, {"1.1.0", "1.0.9"}, {"1.0.0", "0.1.87"}} {
		if !mcpNewer(pair[0], pair[1]) || mcpNewer(pair[1], pair[0]) {
			t.Fatalf("%s should be newer than %s", pair[0], pair[1])
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"schemaVersion":1,"version":"1.0.2","channel":"stable","artifacts":[{"platform":%q,"arch":%q,"url":"app.bin"}]}`, runtime.GOOS, runtime.GOARCH)
	}))
	defer server.Close()
	for current, offered := range map[string]bool{"1.0.11": true, "1.0.12": true, "1.0.2": false, "1.0.3": false} {
		u, err := newUpdater(updateHost{func() {}}, server.URL, current, updaterPublicKey)
		if err != nil {
			t.Fatal(err)
		}
		release, err := u.Check(context.Background())
		if err != nil || (release != nil) != offered {
			t.Fatalf("current %s: release %+v err %v", current, release, err)
		}
	}
}
