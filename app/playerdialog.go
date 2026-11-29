package app

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"gioui.org/io/pointer"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type playerSettings struct {
	Head, Body, Shield, Sword, Hat, Nick string
	Colors                               [5]string
	Ganis                                [8]string
}

var playerGaniNames = [8]string{"idle", "walk", "sit", "push", "pull", "grab", "sword", "sleep"}
var playerColorNames = []string{"", "white", "yellow", "orange", "pink", "red", "darkred", "lightgreen", "green", "darkgreen", "lightblue", "blue", "darkblue", "brown", "cynober", "purple", "darkpurple", "lightgray", "gray", "black"}

func defaultPlayerSettings() playerSettings {
	return playerSettings{
		Head: "head0.png", Body: "body.png", Shield: "no-shield.png", Sword: "sword1.png",
		Nick:  "unknown",
		Ganis: [8]string{"idle.gani", "walk.gani", "sit.gani", "push.gani", "pull.gani", "grab.gani", "sword.gani", "sleep.gani"},
	}
}

func (a *App) drawPlayerSettings(c *ui.Context, window image.Rectangle) {
	w := c.Gtx.Metric.Dp(unit.Dp(560))
	h := c.Gtx.Metric.Dp(unit.Dp(500))
	if h > window.Dy()-20 {
		h = window.Dy() - 20
	}
	r := image.Rect(window.Min.X+(window.Dx()-w)/2, window.Min.Y+80, window.Min.X+(window.Dx()-w)/2+w, window.Min.Y+80+h)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.PanelDark)
	title := image.Rect(r.Min.X+2, r.Min.Y+2, r.Max.X-2, r.Min.Y+36)
	ui.Fill(c.Ops(), title, c.Th.PanelHeader)
	c.Text(image.Rect(title.Min.X+12, title.Min.Y, title.Max.X-40, title.Max.Y), "Player Settings", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	if info, reg := a.area("pcClose").Update(c.Gtx, image.Rect(title.Max.X-32, title.Min.Y, title.Max.X, title.Max.Y), pointer.CursorPointer); info.Clicked {
		a.player = a.playerBackup
		a.showPlayer = false
		reg()
	} else {
		reg()
		ui.DrawIcon(c.Ops(), a.icon("times", c.Th.TextDim), image.Rect(title.Max.X-28, title.Min.Y+11, title.Max.X-14, title.Min.Y+25))
	}
	content := image.Rect(r.Min.X+2, title.Max.Y, r.Max.X-2, r.Max.Y-48)
	ui.Fill(c.Ops(), content, c.Th.DialogBg)
	colW := c.Gtx.Metric.Dp(unit.Dp(200))
	rightW := c.Gtx.Metric.Dp(unit.Dp(172))
	left := image.Rect(content.Min.X, content.Min.Y, content.Min.X+colW, content.Max.Y)
	mid := image.Rect(left.Max.X, content.Min.Y, content.Max.X-rightW, content.Max.Y)
	right := image.Rect(mid.Max.X, content.Min.Y, content.Max.X, content.Max.Y)
	ui.Fill(c.Ops(), right, color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(left.Max.X-1, content.Min.Y, left.Max.X, content.Max.Y), c.Th.PanelDark)
	ui.Fill(c.Ops(), image.Rect(mid.Max.X-1, content.Min.Y, mid.Max.X, content.Max.Y), c.Th.PanelDark)

	field := func(x, y, w int, label, id, value string) string {
		c.TextMid(image.Rect(x, y, x+56, y+26), label, 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 0xff}, ui.AlignStart)
		ir := image.Rect(x+58, y, x+w, y+26)
		ui.Fill(c.Ops(), ir, c.Th.InputBg)
		ui.Stroke(c.Ops(), ir, 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 0xff})
		v, _ := c.Input(a.input(id), image.Rect(ir.Min.X+4, ir.Min.Y+2, ir.Max.X-4, ir.Max.Y-2), value, "")
		return v
	}
	x := left.Min.X + 10
	y := left.Min.Y + 10
	c.Text(image.Rect(x, y, left.Max.X-8, y+16), "APPEARANCE", 11, color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, ui.AlignStart)
	y += 20
	lw := left.Dx() - 20
	if v := field(x, y, lw, "HEAD", "pc_head", a.player.Head); v != a.player.Head {
		a.player.Head = v
	}
	y += 30
	if v := field(x, y, lw, "BODY", "pc_body", a.player.Body); v != a.player.Body {
		a.player.Body = v
	}
	y += 30
	if v := field(x, y, lw, "SHIELD", "pc_shield", a.player.Shield); v != a.player.Shield {
		a.player.Shield = v
	}
	y += 30
	if v := field(x, y, lw, "SWORD", "pc_sword", a.player.Sword); v != a.player.Sword {
		a.player.Sword = v
	}
	y += 30
	if v := field(x, y, lw, "HAT", "pc_hat", a.player.Hat); v != a.player.Hat {
		a.player.Hat = v
	}
	y += 30
	if v := field(x, y, lw, "Nick", "pc_nick", a.player.Nick); v != a.player.Nick {
		a.player.Nick = v
	}
	y += 36
	c.Text(image.Rect(x, y, left.Max.X-8, y+16), "COLORS", 11, color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, ui.AlignStart)
	y += 20
	colorLabels := [5]string{"Skin", "Coat", "Sleeves", "Shoes", "Belt"}
	for i := 0; i < 5; i++ {
		c.TextMid(image.Rect(x, y, x+56, y+24), colorLabels[i], 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 0xff}, ui.AlignStart)
		sel := 0
		for j, n := range playerColorNames {
			if n == a.player.Colors[i] {
				sel = j
			}
		}
		idx := i
		a.dropdownButton(c, fmt.Sprintf("pc_color%d", i), image.Rect(x+58, y, x+lw, y+24), playerColorNames[sel], playerColorNames, sel, func(j int) {
			a.player.Colors[idx] = playerColorNames[j]
		})
		y += 28
	}

	mx := mid.Min.X + 10
	my := mid.Min.Y + 10
	c.Text(image.Rect(mx, my, mid.Max.X-8, my+16), "GANIS", 11, color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, ui.AlignStart)
	my += 20
	mlw := mid.Dx() - 20
	for i := 0; i < 8; i++ {
		c.TextMid(image.Rect(mx, my, mx+46, my+26), strings.Title(playerGaniNames[i]), 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 0xff}, ui.AlignStart)
		ir := image.Rect(mx+48, my, mx+mlw-28, my+26)
		ui.Fill(c.Ops(), ir, c.Th.InputBg)
		ui.Stroke(c.Ops(), ir, 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 0xff})
		if v, _ := c.Input(a.input(fmt.Sprintf("pg_%d", i)), image.Rect(ir.Min.X+4, ir.Min.Y+2, ir.Max.X-4, ir.Max.Y-2), a.player.Ganis[i], ""); v != a.player.Ganis[i] {
			a.player.Ganis[i] = v
		}
		if c.Button(a.bs(fmt.Sprintf("pg_play%d", i)), image.Rect(mx+mlw-24, my, mx+mlw, my+26), "\u25b6", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 2}) {
			a.status = "Preview " + a.player.Ganis[i]
		}
		my += 30
	}

	pr := image.Rect(right.Min.X+12, right.Min.Y+34, right.Min.X+12+148, right.Min.Y+34+148)
	ui.Fill(c.Ops(), pr, color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 0xff})
	ui.Stroke(c.Ops(), pr, 1, c.Th.Border)
	c.Text(image.Rect(right.Min.X+10, right.Min.Y+10, right.Max.X-8, right.Min.Y+26), "PREVIEW", 10, color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, ui.AlignStart)
	if img := playerImage(a.player.Body); img != nil {
		b := img.Bounds()
		src := image.Rect(64, 128, 96, 160)
		if b.Dx() < 96 || b.Dy() < 160 {
			src = b
		}
		ui.DrawSubImage(c.Ops(), img, src, image.Rect(pr.Min.X+42, pr.Min.Y+58, pr.Min.X+106, pr.Min.Y+122), true)
	}
	if img := playerImage(a.player.Head); img != nil {
		b := img.Bounds()
		src := image.Rect(0, 64, 32, 96)
		if b.Dx() < 32 || b.Dy() < 96 {
			src = b
		}
		ui.DrawSubImage(c.Ops(), img, src, image.Rect(pr.Min.X+42, pr.Min.Y+34, pr.Min.X+106, pr.Min.Y+98), true)
	}
	c.Text(image.Rect(right.Min.X+6, pr.Max.Y+4, right.Max.X-6, pr.Max.Y+20), a.player.Ganis[0], 11, color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, ui.AlignCenter)
	if c.Button(a.bs("pcZoomOut"), image.Rect(right.Min.X+40, pr.Max.Y+24, right.Min.X+62, pr.Max.Y+46), "-", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 2}) {
	}
	if c.Button(a.bs("pcZoomIn"), image.Rect(right.Min.X+108, pr.Max.Y+24, right.Min.X+130, pr.Max.Y+46), "+", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 2}) {
	}

	footer := image.Rect(r.Min.X+2, r.Max.Y-46, r.Max.X-2, r.Max.Y-2)
	btn := func(id, label string, rect image.Rectangle, bg color.NRGBA, fg color.NRGBA) bool {
		info, reg := a.area(id).Update(c.Gtx, rect, pointer.CursorPointer)
		fill := bg
		if info.Hover {
			fill = color.NRGBA{R: bg.R + 18, G: bg.G + 18, B: bg.B + 18, A: bg.A}
		}
		ui.Fill(c.Ops(), rect, fill)
		ui.Stroke(c.Ops(), rect, 1, c.Th.Border)
		c.TextMid(rect, label, c.Metrics.BodySize, fg, ui.AlignCenter)
		reg()
		return info.Clicked
	}
	if btn("pcReset", "Reset", image.Rect(footer.Min.X+12, footer.Min.Y+8, footer.Min.X+85, footer.Min.Y+30), color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 0xff}, c.Th.Text) {
		a.player = defaultPlayerSettings()
	}
	if btn("pcApply", "Apply", image.Rect(footer.Max.X-190, footer.Min.Y+8, footer.Max.X-125, footer.Min.Y+30), color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 0xff}, c.Th.Text) {
		a.saveSettings()
		a.status = "Player settings applied"
	}
	if btn("pcOK", "OK", image.Rect(footer.Max.X-120, footer.Min.Y+8, footer.Max.X-65, footer.Min.Y+30), color.NRGBA{R: 0x44, G: 0x72, B: 0xc4, A: 0xff}, c.Th.TextOn) {
		a.saveSettings()
		a.showPlayer = false
	}
	if btn("pcCancel", "Cancel", image.Rect(footer.Max.X-60, footer.Min.Y+8, footer.Max.X-10, footer.Min.Y+30), color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 0xff}, c.Th.Text) {
		a.player = a.playerBackup
		a.showPlayer = false
	}
}

func playerImage(name string) image.Image {
	for _, cand := range []string{name, "images/" + name, "ganis/" + name} {
		if img, err := assets.Image(cand); err == nil && img != nil {
			return img
		}
	}
	return nil
}
