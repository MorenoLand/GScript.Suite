package app

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/audio"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func (a *App) handleKeys(gtx layout.Context) {
	keyFilters := []key.Filter{
		{Name: "S", Required: key.ModShortcut},
		{Name: "N", Required: key.ModShortcut},
		{Name: "O", Required: key.ModShortcut},
		{Name: "Z", Required: key.ModShortcut},
		{Name: "Y", Required: key.ModShortcut},
		{Name: "A", Required: key.ModShortcut},
		{Name: "X", Required: key.ModShortcut},
		{Name: "C", Required: key.ModShortcut},
		{Name: "V", Required: key.ModShortcut},
		{Name: key.NameF1},
		{Name: key.NameF4},
		{Name: key.NameEscape},
		{Name: key.NameDeleteForward},
		{Name: key.NameDeleteBackward},
		{Name: key.NameLeftArrow},
		{Name: key.NameRightArrow},
		{Name: key.NameUpArrow},
		{Name: key.NameDownArrow},
		{Name: key.NameEnter},
		{Name: key.NameReturn},
		{Name: key.NameTab},
		{Name: key.NameSpace},
		{Name: key.NameDeleteBackward},
		{Name: key.NameShift},
		{Name: "E"},
		{Name: "F"},
		{Name: "W"},
		{Name: "A"},
		{Name: "S"},
		{Name: "D"},
		{Name: "1"},
		{Name: "2"},
		{Name: "N"},
	}
	keyFilters = append(keyFilters, a.levelKeyFilters()...)
	if a.keybindCapture != "" {
		keyFilters = append(keyFilters, key.Filter{Optional: key.ModShortcut | key.ModShift | key.ModAlt})
	}
	filters := make([]event.Filter, 0, len(keyFilters)+3)
	filters = append(filters, key.FocusFilter{Target: a}, key.Filter{Name: "[", Required: key.ModShortcut | key.ModShift}, key.Filter{Name: "{", Required: key.ModShortcut | key.ModShift})
	for _, f := range keyFilters {
		f.Focus = a
		filters = append(filters, f)
	}
	for {
		ev, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		switch e := ev.(type) {
		case key.Event:
			a.handleKey(e)
		case key.EditEvent:
			if a.playMode && a.playChatOpen {
				a.playChatText += e.Text
			}
		}
	}
}

func keybindString(ke key.Event) string {
	parts := []string{}
	if ke.Modifiers&key.ModShortcut != 0 {
		parts = append(parts, "Ctrl")
	}
	if ke.Modifiers&key.ModAlt != 0 {
		parts = append(parts, "Alt")
	}
	if ke.Modifiers&key.ModShift != 0 {
		parts = append(parts, "Shift")
	}
	name := string(ke.Name)
	switch ke.Name {
	case key.NameSpace:
		name = "Space"
	case key.NameEscape:
		name = "Esc"
	case key.NameDeleteForward, key.NameDeleteBackward:
		name = "Del"
	case key.NameLeftArrow:
		name = "Left"
	case key.NameRightArrow:
		name = "Right"
	case key.NameUpArrow:
		name = "Up"
	case key.NameDownArrow:
		name = "Down"
	case key.NameEnter, key.NameReturn:
		name = "Enter"
	}
	if len(name) == 1 && len(parts) > 0 {
		name = strings.ToLower(name)
	}
	parts = append(parts, name)
	return strings.Join(parts, "+")
}

func (a *App) anyModal() bool {
	return a.showAbout || a.showSettings || a.showOpen || a.showSaveAs || a.showNewFile || a.showDefaults || a.showGmap || a.showPlayer || a.showConfirm || a.showParticleExp || a.showGaniDefault || a.showGaniImport || a.showGaniImages || a.showGaniExport || a.showObject || a.shot.open || a.mcpOpen() || a.npcModal != nil || a.cssEditor != nil || a.tsDlg != nil || a.tileDlg != tileDlgNone
}

func (a *App) keybindAction(ke key.Event) string {
	if a.anyModal() {
		return ""
	}
	binding := keybindString(ke)
	for _, kb := range a.keybinds {
		if kb.key == binding {
			return kb.action
		}
	}
	return ""
}

func (a *App) staleGaniKey(ke key.Event) bool {
	if a.anyModal() {
		return false
	}
	binding := keybindString(ke)
	for _, kb := range a.keybinds {
		if kb.def == binding && kb.key != binding {
			return true
		}
	}
	return false
}

func (a *App) dispatchGaniKeybind(an *gani.Animation, gv *ganiView, action string) bool {
	dir := ganiEffectiveDir(an, gv.dir)
	pieces := []gani.Piece{}
	if gv.frame >= 0 && gv.frame < len(an.Frames) {
		pieces = an.Frames[gv.frame].Dirs[dir]
	}
	switch action {
	case "Save":
		if sd, doc := a.activeScript(); sd != nil {
			a.saveScriptDoc(doc, sd)
		} else {
			a.saveActive()
		}
	case "Open":
		a.openNativeFile()
	case "Undo":
		if len(gv.undo) > 0 {
			gv.redo = append(gv.redo, an.Clone())
			an = gv.undo[len(gv.undo)-1]
			gv.undo = gv.undo[:len(gv.undo)-1]
			a.docs[a.active].Gani = an
		}
	case "Redo":
		if len(gv.redo) > 0 {
			gv.undo = append(gv.undo, an.Clone())
			an = gv.redo[len(gv.redo)-1]
			gv.redo = gv.redo[:len(gv.redo)-1]
			a.docs[a.active].Gani = an
		}
	case "Play / Pause":
		gv.playing = !gv.playing
		if gv.playing {
			gv.playStart = time.Now()
		}
	case "Zoom In":
		gv.zoomStep(1, image.Point{})
	case "Zoom Out":
		gv.zoomStep(-1, image.Point{})
	case "Deselect / Close":
		gv.pieceSel = -1
		gv.pieceSelSet = map[int]bool{}
	case "Delete Piece":
		if an.Movie || len(gv.pieceSelSet) == 0 {
			return true
		}
		a.ganiSnapshot(an, gv)
		kept := pieces[:0]
		for i, p := range pieces {
			if !gv.pieceSelSet[i] {
				kept = append(kept, p)
			}
		}
		an.Frames[gv.frame].Dirs[dir] = kept
		gv.pieceSelSet = map[int]bool{}
		gv.pieceSel = -1
		a.markGaniDirty(a.docs[a.active])
	case "Select All Sprites":
		if an.Movie {
			return true
		}
		gv.pieceSelSet = map[int]bool{}
		for i := range pieces {
			gv.pieceSelSet[i] = true
		}
		if len(pieces) > 0 {
			gv.pieceSel = 0
			gv.selected = pieces[0].SpriteIndex
		} else {
			gv.pieceSel = -1
		}
		gv.selFrame, gv.selDir = gv.frame, dir
		gv.inputs = map[string]*ui.InputState{}
	case "Cycle Sprite (Shift = add)":
		if len(an.Order) == 0 {
			return true
		}
		idx := 0
		for i, sp := range an.Order {
			if sp == gv.selected {
				idx = i
			}
		}
		gv.selected = an.Order[(idx+1)%len(an.Order)]
		gv.pieceSel = -1
		gv.pieceSelSet = map[int]bool{}
	case "Layer Up":
		if gv.pieceSel >= 0 && gv.pieceSel < len(pieces)-1 && !an.Movie {
			a.ganiSnapshot(an, gv)
			pieces[gv.pieceSel], pieces[gv.pieceSel+1] = pieces[gv.pieceSel+1], pieces[gv.pieceSel]
			an.Frames[gv.frame].Dirs[dir] = pieces
			gv.pieceSel++
			a.markGaniDirty(a.docs[a.active])
		}
	case "Layer Down":
		if gv.pieceSel > 0 && gv.pieceSel < len(pieces) && !an.Movie {
			a.ganiSnapshot(an, gv)
			pieces[gv.pieceSel], pieces[gv.pieceSel-1] = pieces[gv.pieceSel-1], pieces[gv.pieceSel]
			an.Frames[gv.frame].Dirs[dir] = pieces
			gv.pieceSel--
			a.markGaniDirty(a.docs[a.active])
		}
	case "Previous Frame":
		gv.frame = clamp(gv.frame-1, 0, max(0, len(an.Frames)-1))
	case "Next Frame":
		gv.frame = clamp(gv.frame+1, 0, max(0, len(an.Frames)-1))
	case "Toggle Panels":
		gv.panelsHidden = !gv.panelsHidden
	case "Reset Editor":
		a.applyDefaultSettings()
		gv.zoom = 1
		gv.panX, gv.panY = 0, 0
		gv.frame = 0
		gv.pieceSel = -1
		gv.pieceSelSet = map[int]bool{}
	case "About / Info":
		a.closeModals()
		a.showAbout = true
	case "Settings":
		a.closeModals()
		a.showSettings = true
	default:
		return false
	}
	return true
}

func (a *App) moveGaniSelection(an *gani.Animation, gv *ganiView, dx, dy int) {
	if an == nil || gv == nil || len(gv.pieceSelSet) == 0 || gv.frame < 0 || gv.frame >= len(an.Frames) {
		return
	}
	dir := ganiEffectiveDir(an, gv.dir)
	pieces := an.Frames[gv.frame].Dirs[dir]
	a.ganiSnapshot(an, gv)
	for i := range gv.pieceSelSet {
		if i >= 0 && i < len(pieces) {
			pieces[i].XOffset += dx
			pieces[i].YOffset += dy
		}
	}
	an.Frames[gv.frame].Dirs[dir] = pieces
	if gv.pieceSel >= 0 && gv.pieceSel < len(pieces) {
		pc := &pieces[gv.pieceSel]
		ganiInput(gv, "itemPosX", strconv.Itoa(pc.XOffset)).SetText(strconv.Itoa(pc.XOffset))
		ganiInput(gv, "itemPosY", strconv.Itoa(pc.YOffset)).SetText(strconv.Itoa(pc.YOffset))
	}
	a.markGaniDirty(a.docs[a.active])
}

func (a *App) handleKey(ke key.Event) {
	if p := &a.tool.particle; ke.State == key.Press && ke.Modifiers.Contain(key.ModShortcut) && (ke.Name == "Z" || ke.Name == "Y") && a.active >= 0 && a.active < len(a.docs) && a.docs[a.active].Kind == KindParticle && p.nodeGraph && !p.showCode {
		if ke.Name == "Y" || ke.Modifiers.Contain(key.ModShift) {
			a.stepParticleGraph(1)
		} else {
			a.stepParticleGraph(-1)
		}
		return
	}
	if (ke.Name == "[" || ke.Name == "{") && ke.Modifiers.Contain(key.ModShortcut|key.ModShift) {
		if ke.State == key.Press {
			a.togglePerfOverlay()
		}
		return
	}
	if a.keybindCapture != "" && ke.State == key.Press {
		if ke.Name == key.NameEscape {
			a.keybindCapture = ""
			a.status = "Rebind cancelled"
			return
		}
		binding := keybindString(ke)
		if strings.HasPrefix(a.keybindCapture, "level:") {
			if ke.Name == key.NameCtrl || ke.Name == key.NameShift || ke.Name == key.NameAlt || ke.Name == key.NameSuper || ke.Name == key.NameCommand {
				return
			}
			binding = refBinding(ke)
		}
		a.assignKeybind(a.keybindCapture, binding)
		return
	}
	if a.handleLevelKey(ke) {
		return
	}
	if ke.State == key.Press {
		if an, gv, _ := a.activeGani(); an != nil {
			if action := a.keybindAction(ke); action != "" && a.dispatchGaniKeybind(an, gv, action) {
				return
			}
			if a.staleGaniKey(ke) {
				return
			}
			if !a.playMode && !an.Movie && !a.anyModal() {
				dirOf := func(name key.Name) (int, bool) {
					switch name {
					case key.NameUpArrow, "W":
						return 0, true
					case key.NameLeftArrow, "A":
						return 1, true
					case key.NameDownArrow, "S":
						return 2, true
					case key.NameRightArrow, "D":
						return 3, true
					}
					return 0, false
				}
				isArrow := func(name key.Name) bool {
					return name == key.NameUpArrow || name == key.NameLeftArrow || name == key.NameDownArrow || name == key.NameRightArrow
				}
				isWASD := func(name key.Name) bool {
					return name == "W" || name == "A" || name == "S" || name == "D"
				}
				if d, ok := dirOf(ke.Name); ok && ((a.swapKeys && isArrow(ke.Name)) || (!a.swapKeys && isWASD(ke.Name))) {
					gv.dir = d
					return
				}
				if (a.swapKeys && isWASD(ke.Name)) || (!a.swapKeys && isArrow(ke.Name)) {
					dx, dy := 0, 0
					switch ke.Name {
					case key.NameUpArrow, "W":
						dy = -1
					case key.NameLeftArrow, "A":
						dx = -1
					case key.NameDownArrow, "S":
						dy = 1
					case key.NameRightArrow, "D":
						dx = 1
					}
					a.moveGaniSelection(an, gv, dx, dy)
					return
				}
			}
		}
	}
	if !a.playMode && ke.State == key.Press && a.pasteActive {
		if ke.Name == key.NameEscape || ke.Name == key.NameDeleteForward || ke.Name == key.NameDeleteBackward {
			a.pasteActive = false
			return
		}
	}
	if !a.playMode && ke.State == key.Press && ke.Name == key.NameEscape && (a.floatEd != nil || a.stampArmed) && !a.anyModal() {
		if a.floatEd != nil {
			a.cancelFloatingStamp()
		} else {
			a.stampArmed = false
		}
		return
	}
	if !a.playMode && ke.State == key.Press && len(a.docs) > 0 && a.docs[a.active].Kind == KindLevelGen && ke.Modifiers&key.ModShortcut != 0 && ke.Modifiers&key.ModAlt == 0 && !a.anyModal() {
		switch ke.Name {
		case "Z":
			a.undoLevelGen()
			return
		case "Y":
			a.redoLevelGen()
			return
		}
	}
	if !a.playMode && ke.State == key.Press && len(a.docs) > 0 && a.docs[a.active].Kind == KindSetshape {
		s := &a.tool.setshape
		if s.ShowSetimgName && ke.Name == key.NameEscape {
			s.ShowSetimgName = false
			return
		}
		if ke.Modifiers&key.ModShortcut != 0 && !s.ShowOutput && !s.ShowImport && !s.ShowSetimg && !s.ShowSetimgName {
			switch ke.Name {
			case "Z":
				if ke.Modifiers&key.ModShift != 0 {
					a.redoSetshape()
				} else {
					a.undoSetshape()
				}
				return
			case "Y":
				a.redoSetshape()
				return
			}
		}
		if s.CutMode && s.SelActive {
			switch ke.Name {
			case "1":
				appendSetimgpart(s, "")
				return
			case "2":
				s.ShowSetimgName = true
				s.SetimgNameInput.SetText("")
				return
			}
		}
	}
	if !a.playMode && ke.State == key.Press && len(a.docs) > 0 && a.docs[a.active].Kind == KindLevel {
		if ke.Modifiers&key.ModShortcut != 0 {
			switch ke.Name {
			case "C":
				a.copySelection(false)
				return
			case "X":
				a.copySelection(true)
				return
			case "V":
				a.pasteSelection()
				return
			}
		}
		if ke.Name == key.NameDeleteForward || ke.Name == key.NameDeleteBackward {
			a.deleteSelection()
			return
		}
	}
	if a.playMode && a.playChatOpen {
		if ke.State == key.Press {
			switch ke.Name {
			case key.NameEscape, key.NameTab:
				a.closePlayChat()
			case key.NameEnter, key.NameReturn:
				a.submitPlayChat()
			case key.NameDeleteBackward:
				r := []rune(a.playChatText)
				if len(r) > 0 {
					a.playChatText = string(r[:len(r)-1])
				}
			case key.NameUpArrow:
				if len(a.playChatHistory) > 0 {
					if a.playChatIdx < len(a.playChatHistory)-1 {
						a.playChatIdx++
					}
					a.playChatText = a.playChatHistory[a.playChatIdx]
				}
			case key.NameDownArrow:
				if a.playChatIdx > 0 {
					a.playChatIdx--
					a.playChatText = a.playChatHistory[a.playChatIdx]
				} else {
					a.playChatIdx = -1
					a.playChatText = ""
				}
			}
		}
		return
	}
	if a.playMode {
		if ke.State == key.Press {
			if ke.Name == key.NameTab || a.levelKeyIs(ke, "openChat") {
				a.openPlayChat()
				return
			}
			if a.levelKeyIs(ke, "debugInfo") {
				a.playMouseTile = !a.playMouseTile
				return
			}
			if a.levelKeyIs(ke, "debugOverlay") {
				a.playColDebug = !a.playColDebug
				return
			}
			if a.levelKeyIs(ke, "editBypass") {
				a.playBypass = !a.playBypass
				return
			}
			if ke.Name == "N" {
				a.playNoclip = !a.playNoclip
			}
			if a.playSignOpen {
				if isPlayActionKey(ke.Name) && !a.playMoveWasDown {
					a.playMoveWasDown = true
					a.advancePlaySign()
					return
				}
			}
			if !a.playSignOpen && !(a.levelKeyIs(ke, "hide") && a.tryPlayHide()) && a.levelKeyIs(ke, "grab") {
				a.tryPlayGrab()
			}
			if ke.Name == "F" && !a.playSignOpen {
				if a.playCarrying != "" {
					a.throwPlayObject()
				} else if !a.objectPickup || !a.tryLiftPlayObject() {
					a.tryPlayGrab()
				}
			}
			if ke.Name == key.NameSpace && a.linkPick != nil {
				a.pinLinkDestination()
				return
			}
			if ke.Name == key.NameSpace && !a.playSignOpen {
				if a.playCarrying != "" {
					a.throwPlayObject()
				} else {
					a.startPlayAttack()
				}
			}
		}
		if a.levelKeyIs(ke, "grab") {
			a.keyGrab = ke.State == key.Press
		}
		switch ke.Name {
		case key.NameLeftArrow, "A":
			a.keyLeft = ke.State == key.Press
		case key.NameRightArrow, "D":
			a.keyRight = ke.State == key.Press
		case key.NameUpArrow, "W":
			a.keyUp = ke.State == key.Press
		case key.NameDownArrow, "S":
			a.keyDown = ke.State == key.Press
		}
		if !a.keyLeft && !a.keyRight && !a.keyUp && !a.keyDown && ke.Name != key.NameSpace && ke.Name != "E" && ke.Name != "F" {
			a.playMoveWasDown = false
		}
	}
	if ke.State != key.Press {
		return
	}
	if ke.Name == key.NameEscape && a.linkPick != nil && !a.playMode {
		if a.linkPick.confirm {
			a.linkPick.confirm = false
			a.linkPick.panelOff = image.Point{}
		} else {
			a.cancelLinkPick(true)
		}
		return
	}
	switch ke.Name {
	case key.NameEscape:
		if a.playMode {
			a.playMode = false
		} else if a.showAbout || a.showSettings || a.showOpen || a.showSaveAs || a.showNewFile || a.showDefaults || a.showGmap || a.showPlayer || a.showConfirm || a.showParticleExp || a.showGaniDefault || a.showGaniImport || a.showGaniImages || a.showGaniExport || a.npcModal != nil || a.cssEditor != nil || a.tsDlg != nil || a.tileDlg != tileDlgNone || a.menu != "" || a.dropdownID != "" {
			a.showAbout, a.showSettings, a.showOpen, a.showSaveAs, a.showNewFile, a.showDefaults, a.showGmap, a.showPlayer, a.showConfirm, a.showParticleExp, a.showGaniDefault, a.showGaniImport, a.showGaniImages, a.showGaniExport = false, false, false, false, false, false, false, false, false, false, false, false, false, false
			a.npcModal, a.tsDlg = nil, nil
			a.tileDlg = tileDlgNone
			a.menu = ""
			a.dropdownID = ""
		}
		return
	case key.NameF1:
		was := a.showAbout
		a.closeModals()
		a.showAbout = !was
		return
	case key.NameF4:
		a.togglePlay()
		return
	}
	if a.playMode {
		return
	}
	if ke.Modifiers&key.ModShortcut != 0 {
		switch ke.Name {
		case "S":
			if sd, doc := a.activeScript(); sd != nil {
				a.saveScriptDoc(doc, sd)
			} else {
				a.saveActive()
			}
		case "N":
			a.closeModals()
			a.showNewFile = true
		case "O":
			a.closeModals()
			a.openNativeFile()
		case "Z":
			if an, gv, _ := a.activeGani(); an != nil {
				if len(gv.undo) > 0 {
					gv.redo = append(gv.redo, an.Clone())
					an = gv.undo[len(gv.undo)-1]
					gv.undo = gv.undo[:len(gv.undo)-1]
					a.docs[a.active].Gani = an
				}
			} else if ed := a.activeLevel(); ed != nil {
				ed.Undo()
			}
		case "X":
			if a.active >= 0 && a.docs[a.active].Kind == KindLevel {
				a.copySelection(true)
			}
		case "C":
			if a.active >= 0 && a.docs[a.active].Kind == KindLevel {
				a.copySelection(false)
			}
		case "V":
			if a.active >= 0 && a.docs[a.active].Kind == KindLevel {
				a.pasteSelection()
			}
		case "Y":
			if an, gv, _ := a.activeGani(); an != nil {
				if len(gv.redo) > 0 {
					gv.undo = append(gv.undo, an.Clone())
					an = gv.redo[len(gv.redo)-1]
					gv.redo = gv.redo[:len(gv.redo)-1]
					a.docs[a.active].Gani = an
				}
			} else if ed := a.activeLevel(); ed != nil {
				ed.Redo()
			}
		case "A":
			if an, gv, _ := a.activeGani(); an != nil && !an.Movie && gv.frame >= 0 && gv.frame < len(an.Frames) {
				dir := gv.dir
				if dir < 0 || dir > 3 {
					dir = 2
				}
				pieces := an.Frames[gv.frame].Dirs[dir]
				gv.pieceSelSet = map[int]bool{}
				for i := range pieces {
					gv.pieceSelSet[i] = true
				}
				if len(pieces) > 0 {
					gv.pieceSel = 0
					gv.selected = pieces[0].SpriteIndex
				} else {
					gv.pieceSel = -1
				}
				gv.selFrame, gv.selDir = gv.frame, dir
				gv.inputs = map[string]*ui.InputState{}
			}
		}
	}
	if ke.Name == key.NameDeleteForward || ke.Name == key.NameDeleteBackward {
		if an, gv, _ := a.activeGani(); an != nil && !an.Movie && len(gv.pieceSelSet) > 0 && gv.frame >= 0 && gv.frame < len(an.Frames) {
			dir := gv.dir
			if dir < 0 || dir > 3 {
				dir = 2
			}
			pieces := an.Frames[gv.frame].Dirs[dir]
			a.ganiSnapshot(an, gv)
			kept := pieces[:0]
			for i, p := range pieces {
				if !gv.pieceSelSet[i] {
					kept = append(kept, p)
				}
			}
			an.Frames[gv.frame].Dirs[dir] = kept
			gv.pieceSelSet = map[int]bool{}
			gv.pieceSel = -1
			a.markGaniDirty(a.docs[a.active])
		} else if a.active >= 0 && a.docs[a.active].Kind == KindLevel {
			a.deleteSelection()
		}
	}
}

func ganiNew() *gani.Animation { return gani.New() }

func (a *App) togglePlay() {
	if a.active < 0 || a.docs[a.active].Kind != KindLevel {
		return
	}
	a.playMode = !a.playMode
	if a.playMode {
		ed := a.docs[a.active].Level
		titleH := 0
		if tb, ok := ui.DebugRects()["titlebar"]; ok {
			titleH = tb[3]
		}
		playH := a.winH - titleH - 83
		playW := a.winW
		zoom := ed.Zoom
		if zoom < 1 {
			zoom = 1
		}
		spawnX := float64(playW/2-ed.PanX) / float64(zoom)
		spawnY := float64(playH/2-ed.PanY) / float64(zoom)
		a.playX = spawnX + 24
		a.playY = spawnY + 25
		a.playZoom = zoom
		a.playDir = 2
		a.playStart = a.lastFrame
		a.playNickTimer = 5
		a.playShowGrid = true
		a.playSnap = true
		a.playMouseTile, a.playBypass = false, false
		a.playingLevel = ed
		a.playGani = a.pGani(0, "idle.gani")
		a.playFrame = 0
		a.playFrameTimer = 0
		a.playNoclip = false
		a.playAttackTimer = 0
		a.playGrabbing, a.playPushing, a.playPushTime = false, false, 0
		a.playCarrying = ""
		a.playHidden = false
		a.playHiddenType = ""
		a.playSignLines = nil
		a.playSignPage = 0
		a.playSignOpen = false
		a.playSignLock = false
		a.playMoveWasDown = false
		a.playTouchTimer = 0
		a.playNPCLock = -1
		a.playChatOpen = false
		a.playChatText = ""
		a.playChatHistory = nil
		a.playChatIdx = -1
		a.playChatMsg = ""
		a.playChatTimer = 0
		a.playLifts = nil
		a.playThrows, a.playLeaps = nil, nil
		a.playGaniCache = map[string]*gani.Animation{}
		a.playLinkActive = map[int]bool{}
		a.playWarpCooldown = 0
	} else {
		a.restorePlayLifts()
		a.playSignOpen = false
		a.playChatOpen = false
		a.playChatMsg = ""
	}
	a.keyLeft, a.keyRight, a.keyUp, a.keyDown = false, false, false, false
}

func (a *App) drawPlay(c *ui.Context, r image.Rectangle) {
	ed := a.playingLevel
	if ed == nil {
		a.playMode = false
		return
	}
	a.stepPlay(c, ed)
	zoom := a.playZoom
	if zoom < 1 {
		zoom = 1
	}
	oldPanX, oldPanY := ed.PanX, ed.PanY
	oldZoom := ed.Zoom
	ed.Zoom = zoom
	ed.PanX = r.Dx()/2 - int(a.playX)*zoom
	ed.PanY = r.Dy()/2 - int(a.playY)*zoom
	ui.Fill(c.Ops(), r, a.voidColor)
	sel := level.Selection{}
	level.Render(c, r, ed, level.RenderOptions{ShowGrid: a.playShowGrid, ShowLinks: false, ShowSigns: true, ShowNPCs: true, Selection: &sel, Void: a.voidColor, PlayFlowers: a.playFlowers, FlowerTime: a.playFlowersTime, ShowPlaceholders: a.showPlaceholders, GifAnimations: a.gifAnimations, GifTime: float64(c.Gtx.Now.UnixNano()) / 1e9, NickSize: a.nickFontSize, ChatSize: a.chatFontSize})
	raise := int(a.playLift(ed) * float64(zoom))
	ed.PanY -= raise
	a.drawPlayPlayer(c, r, ed, zoom)
	ed.PanY += raise
	a.drawPlayEffects(c, r, ed, zoom)
	// Name label above the player matches the play-mode canvas label.
	if a.playNickTimer > 0 {
		nickBase := a.nickFontSize
		if nickBase <= 0 {
			nickBase = 20
		}
		nickSize := nickBase * zoom
		nick := a.player.Nick
		if nick == "" {
			nick = "unknown"
		}
		nh := c.Fonts.Measure(c.Gtx, nick, unit.Sp(nickSize), "TempusSansITC", 1<<20, ui.AlignStart).Y
		nw := c.Fonts.Measure(c.Gtx, nick, unit.Sp(nickSize), "TempusSansITC", 1<<20, ui.AlignStart).X
		nx, nickTop := r.Min.X+ed.PanX+int(a.playX*float64(zoom))-nw/2, r.Min.Y+ed.PanY-raise+int((a.playY+25.5)*float64(zoom))-max(0, nh-int(nickSize))*3/4
		nr := image.Rect(nx, nickTop, nx+nw+8, nickTop+nh)
		c.TextFont(image.Rect(nr.Min.X+2, nr.Min.Y+2, nr.Max.X+2, nr.Max.Y+2), nick, unit.Sp(nickSize), "TempusSansITC", color.NRGBA{R: 20, G: 40, B: 200, A: 255}, ui.AlignStart)
		c.TextFont(nr, nick, unit.Sp(nickSize), "TempusSansITC", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 255}, ui.AlignStart)
		c.TextFont(image.Rect(nr.Min.X+1, nr.Min.Y, nr.Max.X+1, nr.Max.Y), nick, unit.Sp(nickSize), "TempusSansITC", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 255}, ui.AlignStart)
	}
	if a.playChatMsg != "" {
		chatSize := max(8.0, float64(a.chatFontSize)*float64(zoom))
		baseline := r.Min.Y + r.Dy()/2 - 23*zoom - 16 - raise
		nh := c.Fonts.Measure(c.Gtx, a.playChatMsg, unit.Sp(chatSize), "TempusSansITC", 1<<20, ui.AlignStart).Y
		ny := baseline - nh
		nw := c.Fonts.Measure(c.Gtx, a.playChatMsg, unit.Sp(chatSize), "TempusSansITC", 1<<20, ui.AlignStart).X
		nx := r.Min.X + (r.Dx()-nw)/2
		c.TextFont(image.Rect(nx+2, ny+2, nx+nw+2, ny+nh+2), a.playChatMsg, unit.Sp(chatSize), "TempusSansITC", color.NRGBA{R: 20, G: 40, B: 200, A: 255}, ui.AlignStart)
		c.TextFont(image.Rect(nx, ny, nx+nw, ny+nh), a.playChatMsg, unit.Sp(chatSize), "TempusSansITC", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 255}, ui.AlignStart)
	}
	// Canvas controls overlay: grid, centre view, snap.
	ctrl := func(id string, idx int, iconName string, active bool) bool {
		cell := c.Gtx.Metric.Dp(unit.Dp(34))
		gap := c.Gtx.Metric.Dp(unit.Dp(4))
		rr := image.Rect(r.Min.X+gap+idx*(cell+gap), r.Min.Y+gap, r.Min.X+gap+idx*(cell+gap)+cell, r.Min.Y+gap+cell)
		info, reg := a.area(id).Update(c.Gtx, rr, pointer.CursorPointer)
		fill := c.Th.PanelHeader
		if active {
			fill = color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}
		}
		ui.Raised(c.Ops(), rr, fill, c.Th.BorderLight, c.Th.Border)
		if active {
			ui.Stroke(c.Ops(), rr, 1, color.NRGBA{R: 0x4a, G: 0x9e, B: 0xff, A: 0xff})
		}
		is := c.Gtx.Metric.Dp(unit.Dp(16))
		ui.DrawIcon(c.Ops(), a.icon(iconName, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}), image.Rect(rr.Min.X+(cell-is)/2, rr.Min.Y+(cell-is)/2, rr.Min.X+(cell-is)/2+is, rr.Min.Y+(cell-is)/2+is))
		reg()
		return info.Clicked
	}
	if ctrl("playGrid", 0, "th", a.playShowGrid) {
		a.playShowGrid = !a.playShowGrid
	}
	ctrl("playCenter", 1, "crosshairs", false)
	if ctrl("playSnap", 2, "magnet", a.playSnap) {
		a.playSnap = !a.playSnap
	}
	a.drawPlayStatus(c, r, ed, zoom)
	ed.PanX, ed.PanY = oldPanX, oldPanY
	ed.Zoom = oldZoom
}

// updatePlay advances the player, timers and animation of play mode by dt seconds.
func (a *App) updatePlay(ed *level.Editor, dt float64) {
	speed := 192.0
	dx, dy := 0.0, 0.0
	pulling := a.holdPlayGrab()
	if !a.playSignOpen && a.playAttackTimer <= 0 && !a.playGrabbing {
		if a.keyLeft {
			dx -= 1
			a.playDir = 1
		}
		if a.keyRight {
			dx += 1
			a.playDir = 3
		}
		if a.keyUp {
			dy -= 1
			a.playDir = 0
		}
		if a.keyDown {
			dy += 1
			a.playDir = 2
		}
	}
	if dx != 0 && dy != 0 {
		dx *= 0.70710678
		dy *= 0.70710678
	}
	_, _, surfaceSpeed := a.playSurface(ed)
	speed *= surfaceSpeed
	dx *= speed * dt
	dy *= speed * dt
	a.playMoving = dx != 0 || dy != 0
	if a.playHidden {
		dx *= 0.55
		dy *= 0.55
	}
	if a.playFreezeTimer > 0 {
		a.playFreezeTimer -= dt
		if a.playFreezeTimer < 0 {
			a.playFreezeTimer = 0
		}
	}
	if a.playAttackTimer > 0 {
		a.playAttackTimer -= dt
		if a.playAttackTimer <= 0 {
			a.playAttackTimer = 0
		}
	}
	moving := dx != 0 || dy != 0
	blocked := false
	if moving && !a.playSignOpen && a.playFreezeTimer <= 0 {
		if dy < 0 {
			a.touchPlaySign(ed)
		}
		if !a.playSignOpen {
			oldX, oldY := a.playX, a.playY
			if dx != 0 {
				if a.canPlayMove(ed, a.playX+dx, a.playY) {
					a.cornerSlide(ed, dx, 0, true, dx, dy)
					a.playX += dx
				} else {
					a.cornerSlide(ed, dx, 0, false, dx, dy)
				}
			}
			if dy != 0 {
				if a.canPlayMove(ed, a.playX, a.playY+dy) {
					a.cornerSlide(ed, 0, dy, true, dx, dy)
					a.playY += dy
				} else {
					a.cornerSlide(ed, 0, dy, false, dx, dy)
				}
			}
			if a.playX == oldX && a.playY == oldY {
				a.playMoving, blocked = false, true
			}
			a.playX = clampF(a.playX, 16, float64(ed.Level.Width*16-16))
			a.playY = clampF(a.playY, 16, float64(ed.Level.Height*16-16))
			if dy < 0 {
				a.touchPlaySign(ed)
			}
			a.touchPlayNPC(ed)
			a.checkPlayLinks(ed, moving)
		}
	}
	a.updatePush(blocked, dt)
	a.updatePlayLift(dt)
	a.selectPlayGani(ed, pulling)
	a.updatePlayEffects(ed, dt)
	if a.playFlowers {
		a.playFlowersTime += dt
	}
	if a.playSignOpen {
		a.playMoving = false
	}
	if !a.keyLeft && !a.keyRight && !a.keyUp && !a.keyDown {
		a.playMoveWasDown = false
		if !a.playSignOpen {
			a.playSignLock = false
			a.playNPCLock = -1
		}
	}
	if a.playNickTimer > 0 {
		a.playNickTimer -= dt
	}
	if a.playWarpCooldown > 0 {
		a.playWarpCooldown -= dt
	}
	if a.playChatTimer > 0 {
		a.playChatTimer -= dt
		if a.playChatTimer <= 0 {
			a.playChatMsg = ""
		}
	}
	a.advancePlayGani(dt)
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (a *App) drawPlayPlayer(c *ui.Context, r image.Rectangle, ed *level.Editor, zoom int) {
	an := a.playGaniAnim()
	if an == nil {
		return
	}
	if an.Defaults == nil {
		an.Defaults = map[string]string{}
	}
	if a.player.Head != "" {
		an.Defaults["HEAD"] = a.player.Head
	}
	if a.player.Body != "" {
		an.Defaults["BODY"] = a.player.Body
	}
	if a.player.Shield != "" {
		an.Defaults["SHIELD"] = a.player.Shield
	}
	if a.player.Sword != "" {
		an.Defaults["SWORD"] = a.player.Sword
	}
	sx := r.Min.X + ed.PanX + int((a.playX-24)*float64(zoom))
	sy := r.Min.Y + ed.PanY + int((a.playY-25)*float64(zoom))
	skip := map[string]bool{"ATTR1": a.player.Hat == "", "ATTR2": true, "ATTR3": true, "HORSE": true}
	if a.player.Hat != "" {
		an.Defaults["ATTR1"] = a.player.Hat
		skip["ATTR1"] = false
	}
	if a.player.Shield != "" && a.player.Shield != "no-shield.png" {
		skip["SHIELD"] = false
	}
	if cols := a.playColors(); cols != nil {
		gani.RenderAtColored(c, sx, sy, an, a.playFrame, a.playDir, zoom, skip, cols)
	} else {
		gani.RenderAt(c, sx, sy, an, a.playFrame, a.playDir, zoom, skip)
	}
	if a.playHidden {
		shake := 0
		if a.playMoving {
			shake = []int{-1, 0, 1, 0}[int(c.Gtx.Now.UnixMilli()/70)%4]
		}
		drawPlayLiftSprite(c, r, ed, a.playHiddenType, a.playX-16+float64(shake), a.playY-9, zoom)
	} else if a.playCarrying != "" {
		x, y := a.carriedPosition()
		drawPlayLiftSprite(c, r, ed, a.playCarrying, x, y, zoom)
	}
}

var playColorRGB = [][3]uint8{
	{0, 0, 0}, {255, 255, 255}, {255, 255, 0}, {255, 173, 107}, {255, 192, 203},
	{255, 0, 0}, {139, 0, 0}, {144, 238, 144}, {0, 128, 0}, {0, 100, 0},
	{173, 216, 230}, {0, 0, 255}, {0, 0, 139}, {139, 69, 19}, {255, 215, 0},
	{128, 0, 128}, {64, 0, 64}, {211, 211, 211}, {128, 128, 128}, {0, 0, 0},
}

func (a *App) playColors() *[5]color.NRGBA {
	var out [5]color.NRGBA
	any := false
	for i := 0; i < 5 && i < len(a.player.Colors); i++ {
		name := strings.ToLower(strings.TrimSpace(a.player.Colors[i]))
		if name == "" {
			continue
		}
		idx := -1
		for j, n := range playerColorNames {
			if strings.ToLower(n) == name {
				idx = j
				break
			}
		}
		if idx >= 0 && idx < len(playColorRGB) && idx != 0 {
			rgb := playColorRGB[idx]
			out[i] = color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}
			any = true
		}
	}
	if !any {
		return nil
	}
	return &out
}

func (a *App) playGaniAnim() *gani.Animation {
	if a.playGani == "" {
		a.playGani = a.pGani(0, "idle.gani")
	}
	if a.playGaniCache == nil {
		a.playGaniCache = map[string]*gani.Animation{}
	}
	if an, ok := a.playGaniCache[a.playGani]; ok {
		return an
	}
	name := a.playGani
	if !strings.HasSuffix(name, ".gani") {
		name += ".gani"
	}
	var an *gani.Animation
	if data, err := assets.Read("ganis/" + name); err == nil {
		an, _ = gani.Parse(data)
	}
	if an == nil && name != "idle.gani" {
		if data, err := assets.Read("ganis/idle.gani"); err == nil {
			an, _ = gani.Parse(data)
		}
	}
	a.playGaniCache[a.playGani] = an
	return an
}

func (a *App) setPlayGani(name string) {
	if a.playGani == name {
		return
	}
	a.playGani = name
	a.playFrame = 0
	a.playFrameTimer = 0
}

func (a *App) advancePlayGani(dt float64) {
	an := a.playGaniAnim()
	if an == nil || len(an.Frames) == 0 {
		return
	}
	a.playFrameTimer += dt
	for safety := 0; safety < 8; safety++ {
		dur := float64(an.Frames[a.playFrame].Duration) / 1000
		if dur < 1.0/120 {
			dur = 1.0 / 120
		}
		if a.playFrameTimer < dur {
			break
		}
		a.playFrameTimer -= dur
		next := a.playFrame + 1
		if next >= len(an.Frames) {
			if an.NextAni != "" {
				a.setPlayGani(an.NextAni)
				return
			}
			if an.Loop {
				a.playFrame = 0
			}
		} else {
			a.playFrame = next
		}
		if a.playFrame >= 0 && a.playFrame < len(an.Frames) && len(an.Frames[a.playFrame].Sounds) > 0 {
			audio.Play(an.Frames[a.playFrame].Sounds[0].FileName)
		}
	}
	if a.playGani == a.pGani(0, "idle.gani") && len(an.Frames) > 1 {
		return
	}
}

// stepPlay advances play mode by the time since the previous frame.
func (a *App) stepPlay(c *ui.Context, ed *level.Editor) {
	now := c.Gtx.Now
	dt := max(0, min(0.1, now.Sub(a.playStart).Seconds()))
	a.playStart = now
	a.updatePlay(ed, dt)
}

// drawPlayStatus draws the debug overlay and the line at the bottom left, as in the reference player.
func (a *App) drawPlayStatus(c *ui.Context, r image.Rectangle, ed *level.Editor, zoom int) {
	extra := a.drawPlayDebug(c, r, ed, zoom)
	noclip := "OFF"
	if a.playNoclip {
		noclip = "ON"
	}
	if a.playBypass {
		noclip += " EDIT"
	}
	debug := fmt.Sprintf("tile:%d x:%.2f y:%.2f noclip:%s", ed.TileTypeAt(a.playX, a.playY+7), (a.playX-24)/16, (a.playY-25)/16, noclip) + extra
	back := image.Rect(r.Min.X+6, r.Max.Y-22, r.Min.X+6+c.Fonts.Measure(c.Gtx, debug, 13, "monospace", 1<<20, ui.AlignStart).X+8, r.Max.Y-6)
	ui.Fill(c.Ops(), back, color.NRGBA{A: 153})
	c.TextFont(image.Rect(r.Min.X+10, r.Max.Y-20, r.Max.X, r.Max.Y), debug, 13, "monospace", color.NRGBA{R: 0xaa, G: 0xee, B: 0xff, A: 255}, ui.AlignStart)
}
