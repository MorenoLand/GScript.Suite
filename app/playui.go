package app

import (
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/audio"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type playLift struct {
	layer int
	x, y  int
	tiles [4]int
	repl  [4]int
	at    time.Time
}

func isPlayActionKey(name key.Name) bool {
	switch name {
	case key.NameLeftArrow, key.NameRightArrow, key.NameUpArrow, key.NameDownArrow,
		"W", "A", "S", "D", key.NameSpace, "E", "F":
		return true
	}
	return false
}

func (a *App) openPlayChat() {
	if a.playChatOpen || !a.playMode {
		return
	}
	a.playChatOpen = true
	a.playChatText = ""
	a.playChatIdx = -1
	a.keyLeft, a.keyRight, a.keyUp, a.keyDown = false, false, false, false
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *App) closePlayChat() {
	a.playChatOpen = false
	a.playChatText = ""
	a.playChatIdx = -1
	a.keyLeft, a.keyRight, a.keyUp, a.keyDown = false, false, false, false
}

func (a *App) submitPlayChat() {
	msg := strings.TrimSpace(a.playChatText)
	a.closePlayChat()
	if msg == "" {
		return
	}
	if len(a.playChatHistory) == 0 || a.playChatHistory[0] != msg {
		a.playChatHistory = append([]string{msg}, a.playChatHistory...)
		if len(a.playChatHistory) > 30 {
			a.playChatHistory = a.playChatHistory[:30]
		}
	}
	lower := strings.ToLower(msg)
	if strings.HasPrefix(lower, "setnick ") {
		nick := strings.TrimSpace(msg[len("setnick "):])
		nick = regexp.MustCompile(`\(.*\)`).ReplaceAllString(nick, "")
		nick = strings.TrimSpace(nick)
		if r := []rune(nick); len(r) > 30 {
			nick = string(r[:30])
		}
		a.player.Nick = nick
		a.playNickTimer = 4
		return
	}
	if lower == "showname" {
		a.playNickTimer = 4
		return
	}
	a.playChatMsg = msg
	a.playChatTimer = 5
}

var (
	reTouchFunc = regexp.MustCompile(`(?is)onPlayerTouchsMe\s*\(\s*\)\s*\{([\s\S]*?)\}`)
	reTouchIf   = regexp.MustCompile(`(?is)playertouchsme\s*\)?\s*\{?([\s\S]*?)(?:\}|$)`)
	reSay2      = regexp.MustCompile(`(?is)say2\s*(?:\(\s*)?(?:"([\s\S]*?)"|'([\s\S]*?)'|([^;\n)]+))`)
	reSayIndex  = regexp.MustCompile(`(?is)\bsay\s*(?:\(\s*)?(\d+)\s*\)?\s*;`)
	reShape2    = regexp.MustCompile(`(?is)setshape2\s*\(\s*(\d+)\s*,\s*(\d+)\s*,\s*\{([^}]*)\}`)
	reShape1    = regexp.MustCompile(`(?is)setshape\s*\(\s*1\s*,\s*(\d+)\s*,\s*(\d+)`)
)

func npcTouchBody(code string) string {
	if m := reTouchFunc.FindStringSubmatch(code); m != nil {
		return m[1]
	}
	if m := reTouchIf.FindStringSubmatch(code); m != nil {
		return m[1]
	}
	return ""
}

func npcTouchText(ed *level.Editor, o levelfmt.Object) (string, bool) {
	body := npcTouchBody(o.Code)
	if body == "" {
		return "", false
	}
	if m := reSay2.FindStringSubmatch(body); m != nil {
		text := m[1]
		if text == "" {
			text = m[2]
		}
		if text == "" {
			text = m[3]
		}
		text = strings.TrimSpace(text)
		text = regexp.MustCompile(`(?i)#b`).ReplaceAllString(text, "\n")
		if text != "" {
			return text, true
		}
	}
	if m := reSayIndex.FindStringSubmatch(body); m != nil {
		idx := 0
		for _, c := range m[1] {
			idx = idx*10 + int(c-'0')
		}
		n := 0
		for _, s := range ed.Level.Objects {
			if s.Type != levelfmt.ObjSign {
				continue
			}
			if n == idx {
				return s.Text, true
			}
			n++
		}
	}
	return "", false
}

func (a *App) openPlaySign(text string) bool {
	text = a.expandPlayerCodes(strings.ReplaceAll(text, "\r", ""))
	text = strings.TrimRight(strings.ReplaceAll(text, "#b", "\n"), " \t\r\n")
	if text == "" {
		return false
	}
	a.playSignLines = strings.Split(text, "\n")
	a.playSignPage = 0
	a.playSignOpen = true
	a.playMoveWasDown = true
	a.playTouchTimer = 0.4
	a.playFreezeTimer, a.playAttackTimer = 0, 0
	return true
}

var (
	rePlayerCode = regexp.MustCompile(`#(K\([^)]*\)|[#12358Lacgmn])`)
	reSetLetters = regexp.MustCompile(`(?i)\bsetletters\s*\(?\s*"?([^;"()]+)`)
	reEnterBlock = regexp.MustCompile(`(?is)(?:playerenters|\bcreated|onPlayerEnters\s*\(\s*\)|onCreated\s*\(\s*\))[^{;]*(?:\{[^}]*?)?\bsetletters\b[^;}]*`)
)

// expandPlayerCodes replaces the number sign codes of a sign text with the player's own words; the suite has no horse, account or guild.
func (a *App) expandPlayerCodes(text string) string {
	words := map[string]string{"#": "#", "1": a.player.Sword, "2": a.player.Shield, "3": a.player.Head, "5": "", "8": a.player.Body, "a": "", "c": a.playChatMsg, "g": "", "m": strings.TrimSuffix(a.playGani, ".gani"), "n": a.player.Nick}
	if a.active >= 0 && a.active < len(a.docs) {
		words["L"] = a.docs[a.active].Title
	}
	return rePlayerCode.ReplaceAllStringFunc(text, func(code string) string {
		if code[1] == 'K' {
			n, _ := strconv.Atoi(strings.TrimSpace(code[3 : len(code)-1]))
			return string([]byte{byte(n)})
		}
		return words[code[1:]]
	})
}

// applyPlayLetters switches the sign font to the picture named by a setletters command in the script.
func (a *App) applyPlayLetters(code string) {
	if m := reSetLetters.FindStringSubmatch(code); m != nil {
		if img := playImage(strings.TrimSpace(m[1])); img != nil {
			a.playLetters = img
		}
	}
}

// enterPlayLetters applies the setletters commands the level's NPCs run when the player enters.
func (a *App) enterPlayLetters(ed *level.Editor) {
	for _, o := range ed.Level.Objects {
		if o.Type == levelfmt.ObjNPC {
			a.applyPlayLetters(reEnterBlock.FindString(o.Code))
		}
	}
}

func playImage(name string) image.Image {
	for _, path := range []string{"images/" + name, name} {
		if img, err := assets.Image(path); err == nil {
			return img
		}
	}
	return nil
}

func (a *App) advancePlaySign(up bool) {
	if !a.playSignOpen {
		return
	}
	if up {
		if a.playSignPage >= 3 {
			audio.Play("nextpage.wav")
			a.playSignPage -= 3
		}
		return
	}
	if a.playSignPage+3 < len(a.playSignLines) {
		audio.Play("nextpage.wav")
		a.playSignPage += 3
		return
	}
	a.closePlaySign()
}

func (a *App) closePlaySign() {
	a.playSignOpen = false
	a.playSignLines = nil
	a.playSignPage = 0
}

// touchPlaySign reads the sign half a tile above the player's collision box when the player faces up and that point is blocked.
func (a *App) touchPlaySign(ed *level.Editor) bool {
	x, y := a.playX, a.playY-8
	if a.playSignOpen || a.playDir != 0 {
		return false
	}
	o, ok := findSignAt(ed, x, y)
	if kind := ed.TileTypeAt(x, y); !ok || kind != 22 && kind != 20 && objectInBox(ed, x, y, x, y) < 0 {
		return false
	}
	return a.openPlaySign(o.Text)
}

func findSignAt(ed *level.Editor, x, y float64) (levelfmt.Object, bool) {
	for _, o := range ed.Level.Objects {
		if o.Type != levelfmt.ObjSign {
			continue
		}
		ox, oy := o.X*16, o.Y*16
		if x >= ox && x <= ox+32 && y >= oy && y <= oy+16 {
			return o, true
		}
	}
	return levelfmt.Object{}, false
}

func (a *App) tryPlayGrab() {
	if !a.playMode || a.playSignOpen {
		return
	}
	ed := a.playingLevel
	if ed == nil {
		return
	}
	facing := [][2]float64{{0, -1}, {-1, 0}, {0, 1}, {1, 0}}[a.playDir]
	fx := a.playX + facing[0]*32
	fy := a.playY + facing[1]*32
	blocking := ed.TileTypeAt(fx, fy) == 22
	nearby := false
	for _, o := range ed.Level.Objects {
		if o.Type != levelfmt.ObjNPC && o.Type != levelfmt.ObjChest && o.Type != levelfmt.ObjSign {
			continue
		}
		o = ed.Placed(o)
		ox, oy := o.X*16, o.Y*16
		if absF(fx-ox) < 32 && absF(fy-oy) < 32 {
			nearby = true
			break
		}
	}
	if blocking || nearby {
		a.setPlayGani(a.pGani(5, "grab.gani"))
		a.playGrabbing, a.playGrabDir = true, a.playDir
	}
}

func absF(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func (a *App) startPlayAttack() {
	if a.playCarrying != "" {
		a.throwPlayObject()
		return
	}
	a.setPlayGani(a.pGani(6, "sword.gani"))
	audio.Play("sword.wav")
	a.playAttackTimer = 0.45
	a.playFreezeTimer = 0.15
	a.trySlayBush()
}

func (a *App) touchPlayNPC(ed *level.Editor) bool {
	if a.playSignOpen || a.playTouchTimer > 0 {
		return false
	}
	px0, py0 := a.playX-8, a.playY-7
	px1, py1 := a.playX+8, a.playY+7
	for i, o := range ed.Level.Objects {
		if o.Type != levelfmt.ObjNPC {
			continue
		}
		if a.playNPCLock == i || npcTouchBody(o.Code) == "" {
			continue
		}
		w, h := npcSize(o)
		o = ed.Placed(o)
		ox, oy := o.X*16, o.Y*16
		if px1 > ox && px0 < ox+w && py1 > oy && py0 < oy+h && a.sayPlayNPC(ed, i) {
			return true
		}
	}
	return false
}

func npcSize(o levelfmt.Object) (float64, float64) {
	if o.Image != "" {
		for _, name := range []string{o.Image, "images/" + o.Image} {
			if img, err := assets.Image(name); err == nil {
				b := img.Bounds()
				if b.Dx() > 0 && b.Dy() > 0 {
					return float64(b.Dx()), float64(b.Dy())
				}
			}
		}
	}
	return 32, 48
}

type npcShape struct {
	kind  int
	w, h  int
	tiles []int
}

var npcShapes = map[string]npcShape{}

func parseNPCShape(code string) npcShape { return level.Memo(npcShapes, code, readNPCShape) }

func readNPCShape(code string) npcShape {
	if m := reShape2.FindStringSubmatch(code); m != nil {
		sh := npcShape{kind: 2}
		sh.w = atoiSafe(m[1])
		sh.h = atoiSafe(m[2])
		for _, part := range strings.Split(m[3], ",") {
			sh.tiles = append(sh.tiles, atoiSafe(strings.TrimSpace(part)))
		}
		return sh
	}
	if m := reShape1.FindStringSubmatch(code); m != nil {
		return npcShape{kind: 1, w: atoiSafe(m[1]), h: atoiSafe(m[2])}
	}
	return npcShape{}
}

func atoiSafe(s string) int {
	v := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			continue
		}
		v = v*10 + int(c-'0')
	}
	return v
}

// blockedByObject mirrors the reference player collision against NPCs and
// chests. It also opens touch dialogues when an NPC blocks movement.
func (a *App) blockedByObject(ed *level.Editor, nx, ny float64) bool {
	if a.playNoclip {
		return false
	}
	i := objectInBox(ed, nx-8, ny, nx+8, ny+14)
	if i >= 0 && ed.Level.Objects[i].Type == levelfmt.ObjNPC && a.playNPCLock != i {
		a.sayPlayNPC(ed, i)
	}
	return i >= 0
}

// sayPlayNPC runs the letters and dialogue of an NPC's touch event and reports whether a sign opened.
func (a *App) sayPlayNPC(ed *level.Editor, i int) bool {
	a.applyPlayLetters(npcTouchBody(ed.Level.Objects[i].Code))
	text, ok := npcTouchText(ed, ed.Level.Objects[i])
	if ok = ok && a.openPlaySign(text); ok {
		a.playNPCLock = i
	}
	return ok
}

// objectInBox returns the index of the first NPC or chest overlapping a box in level pixels, or -1.
func objectInBox(ed *level.Editor, px0, py0, px1, py1 float64) int {
	for i, o := range ed.Level.Objects {
		if o.Type != levelfmt.ObjNPC && o.Type != levelfmt.ObjChest {
			continue
		}
		o = ed.Placed(o)
		ox, oy := o.X*16, o.Y*16
		if o.Type == levelfmt.ObjChest {
			if px1 > ox && px0 < ox+32 && py1 > oy && py0 < oy+32 {
				return i
			}
			continue
		}
		if o.Image == "" && !strings.Contains(strings.ToLower(o.Code), "showcharacter") {
			continue
		}
		sh := parseNPCShape(o.Code)
		if sh.kind == 2 {
			for ty := 0; ty < sh.h; ty++ {
				for tx := 0; tx < sh.w; tx++ {
					if ty*sh.w+tx >= len(sh.tiles) || sh.tiles[ty*sh.w+tx] == 0 {
						continue
					}
					bx, by := ox+float64(tx*16), oy+float64(ty*16)
					if px1 > bx && px0 < bx+16 && py1 > by && py0 < by+16 {
						return i
					}
				}
			}
			continue
		}
		var bx, by, bw, bh float64
		if sh.kind == 1 {
			bx, by, bw, bh = ox, oy, float64(sh.w), float64(sh.h)
		} else if strings.Contains(strings.ToLower(o.Code), "showcharacter") {
			bx, by, bw, bh = ox+8, oy+2, 32, 46
		} else {
			w, h := npcSize(o)
			bx, by, bw, bh = ox, oy, w, h
		}
		if px1 > bx && px0 < bx+bw && py1 > by && py0 < by+bh {
			return i
		}
	}
	return -1
}

var playPatterns = []struct {
	typ  string
	pat  [4]int
	repl [4]int
}{
	{"bush", [4]int{2, 130, 3, 131}, [4]int{1301, 1429, 1302, 1430}},
	{"bush", [4]int{3332, 3460, 3333, 3461}, [4]int{1301, 1429, 1302, 1430}},
	{"vase", [4]int{1308, 1436, 1309, 1437}, [4]int{1850, 1978, 1851, 1979}},
	{"stone", [4]int{258, 386, 259, 387}, [4]int{2362, 2490, 2363, 2491}},
	{"blackstone", [4]int{3742, 3870, 3743, 3871}, [4]int{2362, 2490, 2363, 2491}},
	{"sign", [4]int{16, 144, 17, 145}, [4]int{2106, 2234, 2107, 2235}},
}

func (a *App) playActionPoints() [][2]float64 {
	facing := [][2]float64{{0, -1}, {-1, 0}, {0, 1}, {1, 0}}[a.playDir]
	bx := a.playX + facing[0]*22
	by := a.playY + facing[1]*22
	sx := -facing[1] * 7
	sy := facing[0] * 7
	return [][2]float64{{bx, by}, {bx + sx, by + sy}, {bx - sx, by - sy}}
}

func (a *App) findPlayLift(wx, wy float64, bushesOnly bool) (playLift, string, bool) {
	ed := a.playingLevel
	if ed == nil {
		return playLift{}, "", false
	}
	tx := int(wx / 16)
	ty := int(wy / 16)
	for layer := 0; layer < len(ed.Level.Layers); layer++ {
		for ox := 0; ox < 2; ox++ {
			for oy := 0; oy < 2; oy++ {
				x, y := tx-ox, ty-oy
				if x < 0 || y < 0 || x+1 >= ed.Level.Width || y+1 >= ed.Level.Height {
					continue
				}
				tiles := [4]int{
					ed.Level.GetTile(layer, x, y),
					ed.Level.GetTile(layer, x, y+1),
					ed.Level.GetTile(layer, x+1, y),
					ed.Level.GetTile(layer, x+1, y+1),
				}
				for _, p := range playPatterns {
					if bushesOnly && p.typ != "bush" {
						continue
					}
					if tiles == p.pat {
						return playLift{layer: layer, x: x, y: y, tiles: tiles, repl: p.repl}, p.typ, true
					}
				}
			}
		}
	}
	return playLift{}, "", false
}

func (a *App) applyPlayLift(l playLift, tiles [4]int) {
	ed := a.playingLevel
	if ed == nil {
		return
	}
	ed.Level.SetTile(l.layer, l.x, l.y, tiles[0])
	ed.Level.SetTile(l.layer, l.x, l.y+1, tiles[1])
	ed.Level.SetTile(l.layer, l.x+1, l.y, tiles[2])
	ed.Level.SetTile(l.layer, l.x+1, l.y+1, tiles[3])
	ed.Touch()
}

func (a *App) tryLiftPlayObject() bool {
	if a.playCarrying != "" || a.playHidden || a.playFreezeTimer > 0 {
		return false
	}
	for _, p := range a.playActionPoints() {
		l, typ, ok := a.findPlayLift(p[0], p[1], false)
		if !ok {
			continue
		}
		l.at = time.Now().Add(12 * time.Second)
		a.applyPlayLift(l, l.repl)
		a.playLifts = append(a.playLifts, l)
		a.playCarrying = typ
		a.playFreezeTimer = 0.2
		a.setPlayGani("lift.gani")
		audio.Play("lift.wav")
		return true
	}
	return false
}

func (a *App) trySlayBush() {
	for _, p := range a.playActionPoints() {
		l, _, ok := a.findPlayLift(p[0], p[1], true)
		if !ok {
			continue
		}
		l.at = time.Now().Add(12 * time.Second)
		a.applyPlayLift(l, l.repl)
		a.playLifts = append(a.playLifts, l)
		a.spawnPlayLeaps(float64(l.x*16+16), float64(l.y*16+16), "bush")
		audio.Play("crush.wav")
		return
	}
}

func (a *App) checkPlayLinks(ed *level.Editor, moving bool) {
	if a.playWarpCooldown > 0 || ed == nil || !moving {
		return
	}
	hw, hh := 12.0, 12.0
	pcx, pcy := a.playX, a.playY+7
	next := map[int]bool{}
	for i, o := range ed.Level.Objects {
		if o.Type != levelfmt.ObjLink {
			continue
		}
		lw, lh := o.Width, o.Height
		if lw < 1 {
			lw = 2
		}
		if lh < 1 {
			lh = 2
		}
		lx, ly := o.X*16, o.Y*16
		if pcx+hw+1 > lx && pcx-hw-1 < lx+float64(lw)*16 && pcy+hh+1 > ly && pcy-hh-1 < ly+float64(lh)*16 {
			next[i] = true
			if !a.playLinkActive[i] {
				a.triggerPlayLink(o)
				return
			}
		}
	}
	a.playLinkActive = next
}

func (a *App) triggerPlayLink(o levelfmt.Object) {
	raw := strings.TrimSpace(o.NextLevel)
	if raw == "" {
		return
	}
	base := raw
	for _, ext := range []string{".nw", ".graal", ".zelda"} {
		if strings.HasSuffix(strings.ToLower(base), ext) {
			base = base[:len(base)-len(ext)]
			break
		}
	}
	candidates := []string{raw, base + ".nw", base + ".graal", base + ".zelda"}
	var target *level.Editor
	targetIdx := -1
	for i, d := range a.docs {
		if d.Level == nil {
			continue
		}
		names := []string{d.Title, d.Level.Name, d.Level.Title()}
		for _, n := range names {
			n = strings.TrimPrefix(n, "*")
			for _, cand := range candidates {
				if strings.EqualFold(n, cand) {
					target = d.Level
					targetIdx = i
					break
				}
			}
			if target != nil {
				break
			}
		}
		if target != nil {
			break
		}
	}
	member := image.Point{}
	for i, d := range a.docs {
		if target != nil || d.Level == nil {
			continue
		}
		for _, m := range d.Level.Members {
			if slices.ContainsFunc(candidates, func(cand string) bool { return strings.EqualFold(m.File(), cand) }) {
				target, targetIdx, member = d.Level, i, image.Pt(m.X*level.MemberSize, m.Y*level.MemberSize)
				break
			}
		}
	}
	for _, cand := range candidates {
		if target != nil {
			break
		}
		path, found := assets.FindWorkspaceFile(cand)
		if a.playingLevel != nil && filepath.IsAbs(a.playingLevel.Path) {
			beside := filepath.Join(filepath.Dir(a.playingLevel.Path), cand)
			if _, err := os.Stat(beside); err == nil {
				path, found = beside, true
			}
		}
		if !found {
			continue
		}
		if ed, err := level.Open(path); err == nil {
			ed.Zoom = a.playZoom
			a.openDocument(&Doc{Kind: KindLevel, Title: ed.Title(), Level: ed})
			target, targetIdx = ed, len(a.docs)-1
		}
	}
	if target == nil {
		for _, cand := range candidates {
			if data, err := assets.Read("levels/" + cand); err == nil {
				if ed, err := level.LoadData(data, cand); err == nil {
					ed.Zoom = a.playZoom
					a.openDocument(&Doc{Kind: KindLevel, Title: ed.Title(), Level: ed})
					target = ed
					targetIdx = len(a.docs) - 1
				}
				break
			}
		}
	}
	if target == nil {
		return
	}
	arrive := func(to string, current float64, cell int) float64 {
		if to = strings.TrimSpace(to); strings.EqualFold(to, "playerx") || strings.EqualFold(to, "playery") {
			return math.Mod(current, level.MemberSize*16) + float64(cell*16)
		}
		v, _ := strconv.ParseFloat(to, 64)
		return (v + float64(cell)) * 16
	}
	a.active = targetIdx
	a.playingLevel = target
	a.playX = arrive(o.NextX, a.playX-24, member.X) + 24
	a.playY = arrive(o.NextY, a.playY-25, member.Y) + 25
	a.playX = clampF(a.playX, 16, float64(target.Level.Width*16-16))
	a.playY = clampF(a.playY, 16, float64(target.Level.Height*16-16))
	a.playWarpCooldown = 0.5
	a.playLinkActive = map[int]bool{}
	a.playSignOpen = false
	a.playSignLines = nil
	a.enterPlayLetters(target)
}

func (a *App) tryPlayHide() bool {
	if a.playHidden {
		a.playHidden = false
		a.playCarrying = a.playHiddenType
		a.playHiddenType = ""
		a.spawnPlayLeaps(a.playX, a.playY+7, a.playCarrying)
		audio.Play("crush.wav")
		return true
	}
	switch a.playCarrying {
	case "bush", "stone", "blackstone":
		a.playHidden = true
		a.playHiddenType = a.playCarrying
		a.playCarrying = ""
		a.spawnPlayLeaps(a.playX, a.playY+7, a.playHiddenType)
		audio.Play("crush.wav")
		return true
	}
	return false
}

func (a *App) updatePlayLift(dt float64) {
	now := time.Now()
	for i := len(a.playLifts) - 1; i >= 0; i-- {
		l := a.playLifts[i]
		if l.at.After(now) {
			continue
		}
		a.applyPlayLift(l, l.tiles)
		a.playLifts = append(a.playLifts[:i], a.playLifts[i+1:]...)
	}
	if a.playTouchTimer > 0 {
		a.playTouchTimer -= dt
		if a.playTouchTimer < 0 {
			a.playTouchTimer = 0
		}
	}
}

func (a *App) restorePlayLifts() {
	for i := len(a.playLifts) - 1; i >= 0; i-- {
		a.applyPlayLift(a.playLifts[i], a.playLifts[i].tiles)
	}
	a.playLifts = nil
}

func (a *App) drawPlayOverlays(c *ui.Context, window image.Rectangle) {
	if a.playSignOpen {
		a.drawPlaySignPanel(c, window)
	}
	if a.playChatOpen {
		a.drawPlayChatBar(c, window)
	}
}

func (a *App) drawPlaySignPanel(c *ui.Context, window image.Rectangle) {
	letters := a.playLetters
	if letters == nil {
		return
	}
	baseW := float64(c.Gtx.Metric.Dp(unit.Dp(384)))
	maxW := float64(window.Dx() - c.Gtx.Metric.Dp(unit.Dp(32)))
	if maxW < baseW {
		baseW = maxW
	}
	if baseW < 32 {
		return
	}
	s := baseW / 384
	h := 144 * s
	x := float64(window.Min.X) + (float64(window.Dx())-baseW)/2
	y := float64(max(window.Min.Y, min(a.playSignTop, window.Max.Y-int(h))))
	panel := image.Rect(int(x), int(y), int(x+baseW), int(y+h))
	info, reg := a.area("playSignPanel").Update(c.Gtx, panel, pointer.CursorPointer)
	reg()
	if info.Clicked {
		a.advancePlaySign(false)
		if !a.playSignOpen {
			return
		}
	}
	px := func(v float64) int { return int(x + v*s) }
	py := func(v float64) int { return int(y + v*s) }
	pixel := func(x int) color.NRGBA {
		return color.NRGBAModel.Convert(letters.At(letters.Bounds().Min.X+x, letters.Bounds().Min.Y+223)).(color.NRGBA)
	}
	glyph := func(index int, gx, gy float64) {
		src := image.Rect((index%16)*16, (index/16)*32, (index%16)*16+16, (index/16)*32+32).Add(letters.Bounds().Min)
		ui.DrawSubImage(c.Ops(), letters, src, image.Rect(px(gx), py(gy), px(gx+16), py(gy+32)), true)
	}
	for column := 1; column < 23; column++ {
		glyph(0x64, float64(column*16), 0)
		glyph(0x65, float64(column*16), 112)
	}
	for row := 1; row <= 3; row++ {
		glyph(0x66, 0, float64(row*32))
		glyph(0x67, 368, float64(row*32))
	}
	glyph(0x60, 0, 0)
	glyph(0x61, 368, 0)
	glyph(0x62, 0, 112)
	glyph(0x63, 368, 112)
	if fill := pixel(254); fill.A != 0 {
		ui.Fill(c.Ops(), image.Rect(px(16), py(24), px(368), py(112)), fill)
	}
	if fill := pixel(255); fill.A != 0 {
		ui.Fill(c.Ops(), image.Rect(px(24), py(24), px(360), py(104)), fill)
	}
	for row, line := range a.playSignLines[a.playSignPage:minInt(a.playSignPage+3, len(a.playSignLines))] {
		gx, gy := 16.0, float64(16+row*32)
		draw := func(index int) {
			glyph(index, gx, gy)
			gx += float64(levelfmt.SignWidths[index]) * 2
		}
		for i := 0; i < len(line); i++ {
			if strings.HasPrefix(line[i:], "#i") {
				i++
				if end := strings.IndexByte(line[i:], ')'); strings.HasPrefix(line[i+1:], "(") && end > 0 {
					items := strings.Split(line[i+2:i+end], ",")
					if img := playImage(strings.TrimSpace(items[0])); img != nil {
						src := img.Bounds()
						if len(items) >= 5 {
							var n [4]int
							for j := range n {
								n[j], _ = strconv.Atoi(strings.TrimSpace(items[j+1]))
							}
							src = image.Rect(n[0], n[1], n[0]+n[2], n[1]+n[3]).Add(src.Min).Intersect(src)
						}
						ui.DrawSubImage(c.Ops(), img, src, image.Rect(px(gx), py(gy), px(gx+float64(src.Dx())), py(gy+float64(src.Dy()))), true)
						gx += float64(src.Dx())
					}
					i += end
				}
			} else if line[i] == '#' {
				if i+1 >= len(line) {
					break
				}
				if symbol := strings.IndexByte(levelfmt.SignSymbols, line[i+1]); symbol >= 0 {
					for _, index := range levelfmt.SignSymbolGlyphs[symbol] {
						draw(index)
					}
					i++
				} else {
					draw(levelfmt.SignHashGlyph)
				}
			} else if index := strings.IndexByte(levelfmt.SignGlyphs, line[i]); index >= 0 {
				draw(index)
			} else if r, n := utf8.DecodeRuneInString(line[i:]); r != '\r' {
				colorX := 252
				if unicode.IsUpper(r) {
					colorX = 253
				}
				size := unit.Sp(float32(24*s) / c.Gtx.Metric.PxPerSp)
				w := c.Fonts.Measure(c.Gtx, string(r), size, "", 1<<20, ui.AlignStart).X
				c.TextFont(image.Rect(px(gx), py(gy), px(gx)+w+2, py(gy+32)), string(r), size, "", pixel(colorX), ui.AlignStart)
				gx += float64(w) / s
				i += n - 1
			}
		}
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (a *App) drawPlayChatBar(c *ui.Context, window image.Rectangle) {
	w := c.Gtx.Metric.Dp(unit.Dp(380))
	if w > window.Dx()-20 {
		w = window.Dx() - 20
	}
	pad := c.Gtx.Metric.Dp(unit.Dp(10))
	h := c.Gtx.Metric.Dp(unit.Dp(28))
	x := window.Min.X + (window.Dx()-w)/2
	y := window.Max.Y - c.Gtx.Metric.Dp(unit.Dp(16)) - h
	r := image.Rect(x, y, x+w, y+h)
	ui.Fill(c.Ops(), r, color.NRGBA{R: 0, G: 0, B: 0, A: 140})
	ui.Stroke(c.Ops(), r, 1, color.NRGBA{R: 180, G: 180, B: 220, A: 90})
	text := a.playChatText
	col := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	tr := image.Rect(r.Min.X+pad, r.Min.Y, r.Max.X-pad, r.Max.Y)
	ui.WithClip(c.Ops(), tr, func() {
		if text == "" {
			c.TextFont(tr, "Say:", 15, "TempusSansITC", color.NRGBA{R: 255, G: 255, B: 255, A: 130}, ui.AlignStart)
		} else {
			c.TextFont(tr, text, 15, "TempusSansITC", col, ui.AlignStart)
		}
	})
	if (c.Gtx.Now.UnixMilli()/500)%2 == 0 {
		tw := c.Fonts.Measure(c.Gtx, text, 15, "TempusSansITC", 1<<20, ui.AlignStart).X
		cx := tr.Min.X + tw
		ui.Fill(c.Ops(), image.Rect(cx+1, tr.Min.Y+5, cx+2, tr.Max.Y-5), col)
	}
}

func (a *App) pGani(i int, def string) string {
	if i >= 0 && i < len(a.player.Ganis) && a.player.Ganis[i] != "" {
		return a.player.Ganis[i]
	}
	return def
}
