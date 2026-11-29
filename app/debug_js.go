//go:build js

package app

import (
	"encoding/json"
	"fmt"
	"syscall/js"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/particle"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

// The parity harness in build/new-menus.js calls window.gsuite2Layout() to
// read the exact control rectangles of the last rendered frame.
func init() {
	js.Global().Set("gsuite2Layout", js.FuncOf(func(this js.Value, args []js.Value) any {
		rects := ui.DebugRects()
		data, err := json.Marshal(rects)
		if err != nil {
			return "{}"
		}
		return string(data)
	}))
	js.Global().Set("gsuite2State", js.FuncOf(func(this js.Value, args []js.Value) any {
		if currentApp == nil {
			return "{}"
		}
		a := currentApp
		state := map[string]any{
			"dropdownID":  a.dropdownID,
			"uiFont":      a.uiFont,
			"aboutTab":    a.aboutTab,
			"active":      a.active,
			"play":        a.playMode,
			"docs":        len(a.docs),
			"selectedObj": a.selectedObject,
			"pending":     a.pendingBuiltin,
			"objects": func() int {
				if ed := a.activeLevel(); ed != nil {
					return len(ed.Level.Objects)
				}
				return -1
			}(),
			"defaultOff":  a.defaultScroll.Offset,
			"defaultMax":  a.defaultMax,
			"debugMax":    a.debugMax,
			"debugScroll": a.debugScroll,
			"wheelX":      a.wheelX,
			"wheelY":      a.wheelY,
			"wheelDy":     a.wheelDy,
			"tile": func() int {
				if ed := a.activeLevel(); ed != nil {
					return ed.Selected
				}
				return -1
			}(),
			"brushW": func() int {
				if ed := a.activeLevel(); ed != nil {
					return ed.BrushW
				}
				return 0
			}(),
			"brushH": func() int {
				if ed := a.activeLevel(); ed != nil {
					return ed.BrushH
				}
				return 0
			}(),
			"areaX": a.defaultArea.Min.X, "areaY": a.defaultArea.Min.Y, "areaW": a.defaultArea.Dx(), "areaH": a.defaultArea.Dy(),
			"playX": a.playX, "playY": a.playY,
			"signOpen": a.playSignOpen, "chatOpen": a.playChatOpen,
			"carrying": a.playCarrying, "noclip": a.playNoclip,
			"signLock": a.playSignLock, "signLines": len(a.playSignLines), "dir": a.playDir,
			"touchTimer": a.playTouchTimer, "touchCount": a.playTouchCount, "touchBlocked": a.playTouchBlocked,
			"kbScroll": a.settingsKBScroll.Offset, "aboutOff": a.aboutScroll.Offset, "frameMs": a.frameMs, "gscroll": a.ganiScrollDebug, "gscroll2": a.ganiScrollDebug2,
			"confirm": a.showConfirm, "frameNo": a.frameNo,
		}
		if a.active >= 0 && a.active < len(a.docs) {
			state["title"] = a.docs[a.active].Title
			if a.docs[a.active].Kind == KindParticle {
				state["peScroll"] = a.tool.particle.visualScroll
				state["peShowCode"] = a.tool.particle.showCode
				state["peSelected"] = a.tool.particle.selected
			}
		}
		if an, gv, _ := a.activeGani(); gv != nil {
			state["ganiSettings"] = gv.settingsScroll.Offset
			state["ganiZoom"] = gv.zoom
			state["timelineZoom"] = gv.timelineZoom
			state["pieceSel"] = gv.pieceSel
			state["pieceSelCount"] = len(gv.pieceSelSet)
			state["boxSelecting"] = gv.boxSelecting
			state["ganiSelected"] = gv.selected
			state["insertSprite"] = gv.insertSprite
			state["pieceDrag"] = gv.pieceDrag
			if an != nil {
				state["antialias"] = an.Antialias
				state["rotateProjectile"] = an.RotateProjectile
				state["looped"] = an.Loop
				state["continuous"] = an.Continuous
				state["singleDir"] = an.SingleDir
			}
			if an != nil && gv.frame >= 0 && gv.frame < len(an.Frames) {
				dir := gv.dir
				if dir < 0 || dir > 3 {
					dir = 2
				}
				pieces := an.Frames[gv.frame].Dirs[dir]
				dump := make([]string, 0, len(pieces))
				for _, p := range pieces {
					dump = append(dump, fmt.Sprintf("%d:%d,%d", p.SpriteIndex, p.XOffset, p.YOffset))
				}
				state["pieces"] = dump
			}
			if pc := selectedPiece(an, gv); pc != nil {
				state["pieceX"] = pc.XOffset
				state["pieceY"] = pc.YOffset
			}
			state["ganiSprite"] = gv.spriteEditScroll.Offset
			if an != nil {
				state["ganiMovie"] = an.Movie
				state["movieFrames"] = an.FrameCount
			}
		}
		data, _ := json.Marshal(state)
		return string(data)
	}))
	js.Global().Set("gsuite2OpenUtility", js.FuncOf(func(this js.Value, args []js.Value) any {
		if currentApp == nil || len(args) == 0 {
			return "no app"
		}
		switch args[0].String() {
		case "setshape":
			currentApp.openUtility(KindSetshape, "Setshape2")
		case "particle":
			currentApp.openUtility(KindParticle, "Particle Emu")
		case "levelgen":
			currentApp.openUtility(KindLevelGen, "Level Generator")
		case "gmap":
			currentApp.showGmap = true
		default:
			return "unknown"
		}
		if currentApp.win != nil {
			currentApp.win.Invalidate()
		}
		return "ok"
	}))
	js.Global().Set("gsuite2ChangelogRows", js.FuncOf(func(this js.Value, args []js.Value) any {
		rows := make([]map[string]any, 0, len(changelogLayoutCache.rows))
		for _, row := range changelogLayoutCache.rows {
			rows = append(rows, map[string]any{"y": row.y, "h": row.h, "kind": row.kind, "text": row.text, "v": row.version})
		}
		data, _ := json.Marshal(rows)
		return string(data)
	}))
	js.Global().Set("gsuite2OpenGani", js.FuncOf(func(this js.Value, args []js.Value) any {
		if currentApp == nil || len(args) == 0 {
			return "no app"
		}
		name := args[0].String()
		data, err := assets.Read("ganis/" + name)
		if err != nil {
			return err.Error()
		}
		if err := currentApp.openGani(name, data, ""); err != nil {
			return err.Error()
		}
		currentApp.win.Invalidate()
		return "ok"
	}))
	js.Global().Set("gsuite2ParticleVisual", js.FuncOf(func(this js.Value, args []js.Value) any {
		if currentApp == nil {
			return "no app"
		}
		p := &currentApp.tool.particle
		if p.system == nil {
			p.preset = 1
			p.system = particle.New(particle.Presets[1])
			p.zoom = 1
			p.selected = 0
		}
		p.showCode = false
		p.nodeGraph = false
		currentApp.openUtility(KindParticle, "Particle Emulator")
		currentApp.win.Invalidate()
		return "ok"
	}))
	js.Global().Set("gsuite2GaniFrames", js.FuncOf(func(this js.Value, args []js.Value) any {
		if currentApp == nil {
			return "{}"
		}
		an, gv, _ := currentApp.activeGani()
		if an == nil || gv == nil {
			return "{}"
		}
		out := map[string]any{"frame": gv.frame}
		var indices []int
		for i := range an.Frames {
			idx := -1
			dir := gv.dir
			if dir < 0 || dir > 3 {
				dir = 2
			}
			if len(an.Frames[i].Dirs[dir]) > 0 {
				idx = an.Frames[i].Dirs[dir][0].SpriteIndex
			}
			indices = append(indices, idx)
		}
		out["first"] = indices
		data, _ := json.Marshal(out)
		return string(data)
	}))
	js.Global().Set("gsuite2AddSignAtPlayer", js.FuncOf(func(this js.Value, args []js.Value) any {
		if currentApp == nil {
			return false
		}
		a := currentApp
		ed := a.activeLevel()
		if ed == nil {
			return false
		}
		text := "Hello from the sign!\nSecond line.\nThird line.\nFourth line."
		if len(args) > 0 {
			text = args[0].String()
		}
		tx := int(a.playX / 16)
		ty := int(a.playY / 16)
		ed.AddObject(levelfmt.Object{X: float64(tx - 1), Y: float64(ty - 1), Type: levelfmt.ObjSign, Text: text})
		return true
	}))
	js.Global().Set("gsuite2AddNPCAtPlayer", js.FuncOf(func(this js.Value, args []js.Value) any {
		if currentApp == nil {
			return false
		}
		a := currentApp
		ed := a.activeLevel()
		if ed == nil {
			return false
		}
		code := "function onPlayerTouchsMe() {\n  say2(\"Hello from an NPC!\");\n}"
		image := "npc.png"
		if len(args) > 0 {
			code = args[0].String()
		}
		if len(args) > 1 {
			image = args[1].String()
		}
		tx := int(a.playX / 16)
		ty := int(a.playY / 16)
		ed.AddObject(levelfmt.Object{X: float64(tx), Y: float64(ty - 2), Type: levelfmt.ObjNPC, Image: image, Code: code})
		return true
	}))
	js.Global().Set("gsuite2AddLinkAtPlayer", js.FuncOf(func(this js.Value, args []js.Value) any {
		if currentApp == nil {
			return false
		}
		a := currentApp
		ed := a.activeLevel()
		if ed == nil {
			return false
		}
		next := "onlinestartlocal.nw"
		nx, ny := "10", "10"
		if len(args) > 0 {
			next = args[0].String()
		}
		if len(args) > 1 {
			nx = args[1].String()
		}
		if len(args) > 2 {
			ny = args[2].String()
		}
		tx := int(a.playX / 16)
		ty := int(a.playY / 16)
		ed.AddObject(levelfmt.Object{Type: levelfmt.ObjLink, X: float64(tx + 1), Y: float64(ty - 1), Width: 2, Height: 2, NextLevel: next, NextX: nx, NextY: ny})
		return true
	}))
}
