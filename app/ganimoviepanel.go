package app

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

const movieRowHeight = 47

var movieAppearanceKeys = func() []string {
	keys := []string{"head", "body", "sword", "shield", "horse"}
	for _, prefix := range []string{"attr", "param"} {
		for i := 1; i <= 30; i++ {
			keys = append(keys, prefix+strconv.Itoa(i))
		}
	}
	for i := range 5 {
		keys = append(keys, "color"+strconv.Itoa(i))
	}
	return keys
}()

func movieKindLabel(kind string) string {
	switch strings.ToUpper(kind) {
	case "TEXT":
		return "Text"
	case "SPRITE":
		return "Sprite"
	case "SOUND":
		return "Sound"
	}
	return "Actor"
}

func movieOn(value string) bool { return value == "true" || value == "1" }

// drawGaniMoviePanel draws the movie-mode settings group with its kind-specific fields and appearance table.
func (a *App) drawGaniMoviePanel(c *ui.Context, r image.Rectangle, an *gani.Animation, gv *ganiView) {
	ui.Fill(c.Ops(), r, c.Th.Panel)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), c.Th.Border)
	item := a.movieItemByID(an, gv.movieSel)
	kind, state := "CHAR", map[string]string{}
	if item != nil {
		kind = firstNonEmpty(strings.ToUpper(item.Kind), kind)
		state, _, _ = movieState(item, gv.frame)
	}
	lookBase := map[string]int{"CHAR": 679, "SPRITE": 746, "SOUND": 746, "TEXT": 1000}[kind]
	if lookBase == 0 {
		lookBase = 679
	}
	groupH := lookBase + 39
	if gv.movieDefaultsOpen {
		groupH += 35 + len(movieAppearanceKeys)*movieRowHeight
	}
	maxScroll := max(0, groupH+16-r.Dy())
	if d := gv.movieWheel.Update(c.Gtx, r); d.Y != 0 {
		gv.movieScroll.Offset += d.Y
	}
	info, reg := a.area("gmPanelScroll").Update(c.Gtx, r, pointer.CursorDefault)
	reg()
	if info.Scroll.Y != 0 {
		gv.movieScroll.Offset += info.Scroll.Y
	}
	gv.movieScroll.Clamp(maxScroll)
	so := gv.movieScroll.Offset
	defer a.scrollBar(c, "ganiMovieBar", r, &gv.movieScroll.Offset, groupH+16)
	update := func(key, value string) {
		if item == nil {
			return
		}
		if edit := fmt.Sprintf("%d:%d:%s", item.ID, gv.frame, key); gv.movieEdit != edit {
			a.ganiSnapshot(an, gv)
			gv.movieEdit = edit
		}
		raw := movieSet(item.Frames[gv.frame], key, value)
		if value == "" && movieEndsEarlier(item, gv.frame, key) {
			raw = strings.TrimPrefix(raw+","+key+"=", ",")
		}
		if item.Frames == nil {
			item.Frames = map[int]string{}
		}
		item.Frames[gv.frame], state[key] = raw, value
		if key == "name" {
			item.Name = value
		}
		a.markGaniDirty(a.docs[a.active])
	}

	gy := r.Min.Y + 8 - so
	ui.WithClip(c.Ops(), r, func() {
		gr := image.Rect(r.Min.X+9, gy, r.Max.X-8, gy+groupH)
		ui.MarkRect("gmGroup", gr)
		ui.Fill(c.Ops(), gr, c.Th.Panel)
		ui.Stroke(c.Ops(), gr, 1, c.Th.Border)
		c.Text(image.Rect(gr.Min.X+9, gr.Min.Y+7, gr.Max.X-8, gr.Min.Y+25), "Movie Mode", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)

		// Add/delete row.
		bx := gr.Min.X + 9
		by := gr.Min.Y + 35
		var actorIcon image.Image
		if img, err := assets.Image("icons/actor_glyph.png"); err == nil {
			actorIcon = img
		}
		add := func(id, label string, icon image.Image, tip string) bool {
			br := image.Rect(bx, by, bx+40, by+34)
			bx += 44
			return c.Button(a.bs(id), br, label, ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: icon, IconSize: 16, PadX: 1, Tooltip: tip})
		}
		if add("gmAddActor", "", actorIcon, "Add Character Actor") {
			a.movieAddItem(an, gv, "CHAR")
		}
		if add("gmAddText", "T", nil, "Add Text") {
			a.movieAddItem(an, gv, "TEXT")
		}
		if add("gmAddSprite", "S", nil, "Add Sprite") {
			a.movieAddItem(an, gv, "SPRITE")
		}
		if add("gmAddSound", "♪", nil, "Add Sound") {
			a.movieAddItem(an, gv, "SOUND")
		}
		if add("gmDeleteItem", "", a.icon("trash", iconWhite), "Delete Movie Item") {
			a.movieDeleteSelected(an, gv)
		}

		label := func(text string, y int) {
			c.Text(image.Rect(gr.Min.X+9, y, gr.Max.X-9, y+18), text, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		}
		// Frames with stepper.
		label("Frames:", gr.Min.Y+75)
		fr := image.Rect(gr.Min.X+9, gr.Min.Y+96, gr.Max.X-9, gr.Min.Y+126)
		ui.Sunken(c.Ops(), fr, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
		fc := strconv.Itoa(max(1, an.FrameCount))
		if v, _ := c.Input(a.ganiMovieInput(gv, "frames"), image.Rect(fr.Min.X+6, fr.Min.Y, fr.Max.X-30, fr.Max.Y), fc, ""); v != fc {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 && n != an.FrameCount {
				an.FrameCount = n
				if gv.frame >= n {
					gv.frame = n - 1
				}
				a.markGaniDirty(a.docs[a.active])
			}
		}
		upR := image.Rect(fr.Max.X-28, fr.Min.Y+4, fr.Max.X-12, fr.Min.Y+14)
		dnR := image.Rect(fr.Max.X-28, fr.Max.Y-14, fr.Max.X-12, fr.Max.Y-4)
		if info, reg := a.area("gmFramesUp").Update(c.Gtx, upR, pointer.CursorPointer); info.Clicked {
			a.ganiSnapshot(an, gv)
			an.FrameCount = max(1, an.FrameCount+1)
			a.ganiMovieInput(gv, "frames").SetText(strconv.Itoa(an.FrameCount))
			a.markGaniDirty(a.docs[a.active])
		} else {
			reg()
			c.TextMid(upR, "▲", 8, c.Th.Text, ui.AlignCenter)
		}
		if info, reg := a.area("gmFramesDown").Update(c.Gtx, dnR, pointer.CursorPointer); info.Clicked {
			if an.FrameCount > 1 {
				a.ganiSnapshot(an, gv)
				an.FrameCount--
				a.ganiMovieInput(gv, "frames").SetText(strconv.Itoa(an.FrameCount))
				if gv.frame >= an.FrameCount {
					gv.frame = an.FrameCount - 1
				}
				a.markGaniDirty(a.docs[a.active])
			}
		} else {
			reg()
			c.TextMid(dnR, "▼", 8, c.Th.Text, ui.AlignCenter)
		}

		check := func(id, text string, y int, on bool) bool {
			box := image.Rect(gr.Min.X+9, y, gr.Min.X+25, y+16)
			info, reg := a.area(id).Update(c.Gtx, box, pointer.CursorPointer)
			if !info.Clicked {
				reg()
			}
			ui.Fill(c.Ops(), box, c.Th.PanelDark)
			ui.Stroke(c.Ops(), box, 1, c.Th.BorderHover)
			if on {
				ui.CheckMark(c.Ops(), box, iconWhite)
			}
			c.Text(image.Rect(gr.Min.X+33, y-1, gr.Max.X-9, y+17), text, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
			return info.Clicked
		}
		if check("gmAuto", "Automatic Gani Setting", gr.Min.Y+140, !a.movieAutoOff) {
			a.movieAutoOff = !a.movieAutoOff
			a.saveSettings()
		}

		// Selected combo.
		label("Selected:", gr.Min.Y+166)
		names, ids, selIdx := []string{"(none)"}, []int{-1}, 0
		for i := range an.MovieItems {
			it := &an.MovieItems[i]
			current, _, _ := movieState(it, gv.frame)
			names = append(names, fmt.Sprintf("%s %d: %s", movieKindLabel(it.Kind), it.ID, firstNonEmpty(current["name"], it.Name)))
			ids = append(ids, it.ID)
			if it.ID == gv.movieSel {
				selIdx = len(names) - 1
			}
		}
		a.dropdownButton(c, "gmItems", image.Rect(gr.Min.X+9, gr.Min.Y+187, gr.Max.X-9, gr.Min.Y+217), names[selIdx], names, selIdx, func(i int) {
			if i >= 0 && i < len(ids) {
				gv.movieSel = ids[i]
				gv.movieInputs = map[string]*ui.InputState{}
			}
		})

		// Key navigation.
		for i, spec := range []struct{ id, text string }{{"gmPrevKey", "<"}, {"gmAddKey", "+"}, {"gmDelKey", "-"}, {"gmNextKey", ">"}} {
			br := image.Rect(gr.Min.X+9+i*55, gr.Min.Y+217, gr.Min.X+9+i*55+51, gr.Min.Y+247)
			if c.Button(a.bs(spec.id), br, spec.text, ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1}) {
				switch spec.id {
				case "gmPrevKey":
					a.movieKeyNav(an, gv, -1)
				case "gmNextKey":
					a.movieKeyNav(an, gv, 1)
				case "gmAddKey":
					a.movieAddKey(an, gv)
				case "gmDelKey":
					a.movieDeleteKey(an, gv)
				}
			}
		}

		// Kind.
		kinds := []string{"CHAR", "SPRITE", "SOUND", "TEXT"}
		label("Kind:", gr.Min.Y+253)
		a.dropdownButton(c, "gmKind", image.Rect(gr.Min.X+9, gr.Min.Y+274, gr.Max.X-9, gr.Min.Y+304), kind, kinds, max(0, slices.Index(kinds, kind)), func(i int) {
			if item != nil && i >= 0 && i < len(kinds) {
				a.ganiSnapshot(an, gv)
				item.Kind = kinds[i]
				a.markGaniDirty(a.docs[a.active])
			}
		})

		input := func(id, key string, r image.Rectangle, value string) {
			st := a.ganiMovieInput(gv, id)
			syncInput(c, st, value)
			if v, _ := c.Input(st, r, value, ""); v != value {
				update(key, v)
			}
		}
		fieldAt := func(labelText string, y int, key, value string) {
			label(labelText, y)
			ui.MarkRect("gmLabel:"+key, image.Rect(gr.Min.X+9, y, gr.Max.X-9, y+18))
			inR := image.Rect(gr.Min.X+9, y+21, gr.Max.X-9, y+51)
			if key == "text" {
				ui.MarkRect("gmText", inR)
			} else if key == "file" {
				ui.MarkRect("gmSoundFile", inR)
			}
			input(key, key, inR, value)
		}
		name, nameKey := state["name"], "name"
		if item != nil {
			name = firstNonEmpty(name, item.Name)
		}
		if kind == "TEXT" {
			name, nameKey = state["text"], "text"
		}
		label("Name/Text:", gr.Min.Y+310)
		input("name", nameKey, image.Rect(gr.Min.X+9, gr.Min.Y+331, gr.Max.X-9, gr.Min.Y+361), name)
		fieldAt("Ani:", gr.Min.Y+375, "ani", state["ani"])
		fieldAt("Chat:", gr.Min.Y+440, "chat", state["chat"])
		dir := 2
		if v, err := strconv.Atoi(state["dir"]); err == nil {
			dir = clamp(v, 0, 3)
		}
		label("Dir:", gr.Min.Y+505)
		dirNames := []string{"up", "left", "down", "right"}
		a.dropdownButton(c, "gmDir", image.Rect(gr.Min.X+9, gr.Min.Y+526, gr.Max.X-9, gr.Min.Y+556), dirNames[dir], dirNames, dir, func(i int) {
			if i >= 0 && i < 4 {
				update("dir", strconv.Itoa(i))
			}
		})
		fieldAt("Layer:", gr.Min.Y+562, "layer", firstNonEmpty(state["layer"], "1"))
		if check("gmVisible", "Visible", gr.Min.Y+627, movieOn(state["visible"])) {
			update("visible", strconv.FormatBool(!movieOn(state["visible"])))
		}
		if check("gmPlayerLook", "Player Look", gr.Min.Y+653, movieOn(state["playerlook"])) {
			update("playerlook", strconv.FormatBool(!movieOn(state["playerlook"])))
		}

		switch kind {
		case "SPRITE":
			fieldAt("Sprite #:", gr.Min.Y+679, "sprite #", state["sprite #"])
		case "SOUND":
			fieldAt("Sound File:", gr.Min.Y+679, "file", state["file"])
		case "TEXT":
			fieldAt("Text:", gr.Min.Y+679, "text", state["text"])
			for i, f := range []struct{ label, key, value string }{{"Font", "font", state["font"]}, {"Color", "color", state["color"]}, {"Zoom", "zoom", firstNonEmpty(state["zoom"], "1")}} {
				x, y := gr.Min.X+9+i%2*106, gr.Min.Y+738+i/2*68
				ui.MarkRect("gmLabel:"+f.key, image.Rect(x, y, x+100, y+18))
				c.Text(image.Rect(x, y, x+100, y+18), f.label, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
				box := image.Rect(x, y+18, x+100, y+48)
				ui.MarkRect("gm:"+f.key, box)
				input(f.key, f.key, box, f.value)
			}
			for i, f := range []struct{ key, label string }{{"bold", "Bold"}, {"italic", "Italic"}, {"centered", "Centered"}, {"rightaligned", "Right"}, {"underline", "Underline"}, {"strikeout", "Strikeout"}, {"wordwrap", "Wrap"}, {"shaded", "Shaded"}} {
				col, row := i%3, i/3
				br := image.Rect(gr.Min.X+9+col*70, gr.Min.Y+874+row*46, gr.Min.X+9+col*70+64, gr.Min.Y+874+row*46+18)
				ui.MarkRect("gmFlag:"+f.key, br)
				if nv := c.Checkbox(a.bs("gmFlag:"+f.key), br, f.label, movieOn(state[f.key])); nv != movieOn(state[f.key]) {
					update(f.key, strconv.FormatBool(nv))
				}
			}
		}

		toggle := image.Rect(gr.Min.X+9, gr.Min.Y+lookBase, gr.Max.X-9, gr.Min.Y+lookBase+30)
		arrow := "▶"
		if gv.movieDefaultsOpen {
			arrow = "▼"
		}
		if a.dialogButton(c, "gmDefaults", toggle, "Defaults "+arrow) {
			gv.movieDefaultsOpen = !gv.movieDefaultsOpen
		}
		if !gv.movieDefaultsOpen {
			return
		}
		split, head := toggle.Min.X+96, image.Rect(toggle.Min.X, toggle.Max.Y+4, toggle.Max.X, toggle.Max.Y+35)
		cell := func(box image.Rectangle, text string) {
			ui.Stroke(c.Ops(), box, 1, c.Th.Border)
			c.TextMid(image.Rect(box.Min.X+9, box.Min.Y, box.Max.X-4, box.Max.Y), text, 12, c.Th.Text, ui.AlignStart)
		}
		ui.Fill(c.Ops(), head, c.Th.DialogTitle)
		cell(image.Rect(head.Min.X, head.Min.Y, split+1, head.Max.Y), "Head")
		cell(image.Rect(split, head.Min.Y, head.Max.X, head.Max.Y), "Value")
		for i, key := range movieAppearanceKeys {
			y := head.Max.Y + i*movieRowHeight
			if y+movieRowHeight < r.Min.Y || y > r.Max.Y {
				continue
			}
			cell(image.Rect(head.Min.X, y-1, split+1, y+movieRowHeight), strings.ToUpper(key))
			value := image.Rect(split, y-1, head.Max.X, y+movieRowHeight)
			ui.Stroke(c.Ops(), value, 1, c.Th.Border)
			ui.MarkRect("gmLook:"+key, value.Inset(8))
			input("look_"+key, key, value.Inset(8), state[key])
		}
	})
}
