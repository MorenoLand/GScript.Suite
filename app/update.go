package app

import (
	"cmp"
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"
	"time"

	"gioui.org/io/pointer"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

const updateManifestURL = "https://github.com/MorenoLand/GScript.GSuite/releases/latest/download/latest.json"

type updateDialog struct {
	checking, skip, installing bool
	version, problem           string
}

// checkUpdate looks for a newer release, showing progress when asked for and only an offer otherwise.
func (a *App) checkUpdate(asked bool, delay time.Duration) {
	var d *updateDialog
	if asked {
		d = &updateDialog{checking: true}
		a.update = d
	}
	go func() {
		time.Sleep(delay)
		version, err := a.latestVersion()
		a.queueUI(func() { a.finishUpdateCheck(d, version, err) })
		if a.win != nil {
			a.win.Invalidate()
		}
	}()
}

func (a *App) finishUpdateCheck(d *updateDialog, version string, err error) {
	newer := err == nil && version != "" && mcpNewer(version, appVersion()) && version != a.skipUpdate
	switch {
	case d == nil:
		if newer && a.update == nil {
			a.update = &updateDialog{version: version}
		}
	case a.update != d:
	case err != nil:
		d.checking, d.problem = false, "Update check failed: "+err.Error()
	case newer:
		d.checking, d.version = false, version
	default:
		d.checking, d.problem = false, "You're up to date!"
	}
}

func (a *App) drawUpdateDialog(c *ui.Context, window image.Rectangle) {
	d := a.update
	if d == nil {
		return
	}
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	failed := strings.HasPrefix(d.problem, "Update failed")
	offer := d.version != "" && !d.installing && !failed
	width, height := min(dp(360), window.Dx()), dp(92)
	if offer {
		height = dp(150)
	} else if failed {
		height = dp(130)
	}
	r := image.Rect(0, 0, width, height).Add(image.Pt(window.Min.X+(window.Dx()-width)/2, window.Min.Y+dp(48)))
	_, block := a.area("updateBlock").Update(c.Gtx, r, pointer.CursorDefault)
	block()
	title := "Check for Updates"
	if d.version != "" {
		title = "Update Available"
	}
	body := a.dialogFrame(c, r, "updateDialog", title)
	closeR := image.Rect(r.Max.X-dp(32), r.Min.Y+dp(6), r.Max.X-dp(8), r.Min.Y+dp(30))
	ui.MarkRect("updateClose", closeR)
	if c.Button(a.bs("updateClose"), closeR, "×", ui.ButtonOptions{Kind: ui.ButtonTitleBar}) {
		a.update = nil
	}
	line := image.Rect(body.Min.X+dp(14), body.Min.Y+dp(12), body.Max.X-dp(14), body.Max.Y-dp(8))
	if !offer {
		text, col := d.problem, c.Th.Text
		if d.installing {
			text = "Downloading and installing..."
		} else if d.checking {
			text = "Checking for updates..."
		} else if d.problem != "You're up to date!" {
			col = color.NRGBA{R: 0xff, G: 0x6b, B: 0x6b, A: 0xff}
		}
		c.Text(line, text, 13, col, ui.AlignStart)
		return
	}
	headline, headlineColor := "GSuite "+d.version+" is available.", c.Th.Text
	if d.problem != "" {
		headline, headlineColor = d.problem, color.NRGBA{R: 0xff, G: 0x6b, B: 0x6b, A: 0xff}
	}
	c.Text(image.Rect(line.Min.X, line.Min.Y, line.Max.X, line.Min.Y+dp(20)), headline, 13, headlineColor, ui.AlignStart)
	d.skip = c.Checkbox(a.bs("updateSkip"), image.Rect(line.Min.X, line.Min.Y+dp(30), line.Min.X+dp(180), line.Min.Y+dp(52)), "Skip this version", d.skip)
	now := image.Rect(body.Max.X-dp(112), body.Max.Y-dp(34), body.Max.X-dp(10), body.Max.Y-dp(8))
	if a.dialogButton(c, "updateLater", image.Rect(now.Min.X-dp(76), now.Min.Y, now.Min.X-dp(8), now.Max.Y), "Later") {
		a.skipUpdate = ""
		if d.skip {
			a.skipUpdate = d.version
		}
		a.update = nil
		a.saveSettings()
	}
	if a.dialogButton(c, "updateNow", now, "Update Now") {
		a.startInstall(d)
	}
}

// mcpNewer orders major and minor as integers and the patch as decimal digits, so 1.0.2 is newer than 1.0.11.
func mcpNewer(latest, current string) bool {
	parse := func(v string) (out [2]int, patch string) {
		parts := strings.SplitN(strings.SplitN(strings.TrimPrefix(v, "v"), "-", 2)[0], ".", 3)
		for i, part := range parts[:min(2, len(parts))] {
			out[i], _ = strconv.Atoi(part)
		}
		if len(parts) == 3 {
			patch = parts[2]
		}
		return out, patch
	}
	l, lp := parse(latest)
	c, cp := parse(current)
	return cmp.Or(slices.Compare(l[:], c[:]), strings.Compare(lp, cp)) > 0
}

func appVersion() string {
	if entries, ok := changelogList(); ok && len(entries) > 0 {
		return entries[0].Version
	}
	return ""
}

func (a *App) startInstall(d *updateDialog) {
	a.syncDocTitles()
	if slices.ContainsFunc(a.docs, func(x *Doc) bool { return strings.HasPrefix(x.Title, "*") }) {
		d.problem = "Save your open files before updating."
		return
	}
	d.installing, d.problem = true, ""
	go func() {
		err := a.downloadUpdate()
		a.queueUI(func() {
			if err != nil {
				d.installing, d.problem = false, "Update failed: "+err.Error()
			}
		})
		if a.win != nil {
			a.win.Invalidate()
		}
	}()
}
