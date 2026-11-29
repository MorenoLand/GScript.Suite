//go:build !js

package app

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/endpoint"
)

//go:embed wails-updater.key.pub
var updaterPublicKey []byte

var releases struct {
	sync.Mutex
	updater *updater.Updater
}

// The updater runs this executable again as the helper that swaps the downloaded one into place.
func init() { updater.HandleHelperMode() }

type updateHost struct{ quit func() }

type updateWindow struct{}

func (updateWindow) EmitEvent(string, ...any) bool                       { return true }
func (updateWindow) Show()                                               {}
func (updateWindow) Close()                                              {}
func (updateHost) Emit(string, ...any) bool                              { return true }
func (updateHost) OnEvent(string, func(any)) func()                      { return func() {} }
func (updateHost) OpenWindow(updater.WindowOptions) updater.WindowHandle { return updateWindow{} }
func (h updateHost) Quit()                                               { h.quit() }

func newUpdater(host updater.Host, manifestURL, version string, key []byte) (*updater.Updater, error) {
	provider, err := endpoint.New(endpoint.Config{URL: manifestURL})
	if err != nil {
		return nil, err
	}
	u := updater.New(host)
	return u, u.Init(updater.Config{CurrentVersion: version, PublicKey: key, Providers: []updater.Provider{releaseProvider{provider}}})
}

type releaseProvider struct{ updater.Provider }

// Check applies the app's version order in place of the provider's semantic version order.
func (p releaseProvider) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	current := req.CurrentVersion
	req.CurrentVersion = "0.0.0"
	release, err := p.Provider.Check(ctx, req)
	if release != nil && !mcpNewer(release.Version, current) {
		return nil, err
	}
	return release, err
}

func (a *App) releaseUpdater() (*updater.Updater, error) {
	releases.Lock()
	defer releases.Unlock()
	if releases.updater != nil {
		return releases.updater, nil
	}
	u, err := newUpdater(updateHost{a.quitForUpdate}, updateManifestURL, appVersion(), updaterPublicKey)
	if err == nil {
		releases.updater = u
	}
	return u, err
}

func (a *App) quitForUpdate() {
	a.queueUI(func() {
		a.saveSettings()
		a.SaveSession()
		os.Exit(0)
	})
	if a.win != nil {
		a.win.Invalidate()
	}
	time.AfterFunc(5*time.Second, func() { os.Exit(0) })
}

func (a *App) latestVersion() (string, error) {
	u, err := a.releaseUpdater()
	if err != nil {
		return "", err
	}
	release, err := u.Check(context.Background())
	if err != nil || release == nil {
		return "", err
	}
	return release.Version, nil
}

// downloadUpdate downloads, verifies and installs the newest release, then restarts into it.
func (a *App) downloadUpdate() error {
	u, err := a.releaseUpdater()
	if err != nil {
		return err
	}
	ctx := context.Background()
	if _, err := u.Check(ctx); err != nil {
		return err
	}
	if err := u.DownloadAndInstall(ctx); err != nil {
		return err
	}
	if runtime.GOOS != "linux" {
		return u.Restart(ctx)
	}
	if err := openLinuxPackage(u.DownloadedPath()); err != nil {
		return err
	}
	time.AfterFunc(250*time.Millisecond, a.quitForUpdate)
	return nil
}

func openLinuxPackage(staged string) error {
	if staged == "" {
		return fmt.Errorf("updater returned no staged artifact")
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(cache, "GSuite", "updates")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	target := filepath.Join(dir, filepath.Base(staged))
	in, err := os.Open(staged)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if closed := out.Close(); err == nil {
		err = closed
	}
	if err != nil {
		return err
	}
	if err := exec.Command("xdg-open", target).Start(); err != nil {
		return err
	}
	if strings.HasPrefix(filepath.Base(filepath.Dir(staged)), "wails-update-") {
		_ = os.RemoveAll(filepath.Dir(staged))
	}
	return nil
}
