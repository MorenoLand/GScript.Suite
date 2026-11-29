package app

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/x/explorer"
	"github.com/oligo/gvcode"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/theme"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

// Kind identifies a document type.
type Kind int

const (
	KindLevel Kind = iota
	KindGani
	KindParticle
	KindLevelGen
	KindGmapGen
	KindSetshape
	KindBeautify
	KindScript
)

// Doc is one open editor document.
type Doc struct {
	Kind      Kind
	Title     string
	Level     *level.Editor
	Gani      *gani.Animation
	GaniPath  string
	GaniDirty bool
	GV        *ganiView
	Script    *scriptDoc
}

// App is the root model.
type App struct {
	win          *app.Window
	shownTitle   string
	movieAutoOff bool
	theme        *theme.Palette
	metrics      theme.Metrics
	fonts        *ui.Fonts

	docs   []*Doc
	active int

	btn    map[string]*ui.ButtonState
	areas  map[string]*ui.PointerArea
	inputs map[string]*ui.InputState

	tabBar     ui.TabBarState
	tabSnap    tabSnapshot
	tabsBottom int

	levelToolbar      []image.Rectangle
	rightTab          int
	tilesetScroll     int
	tilesetHScroll    int
	tilesetV          int
	tilesetH          int
	tilesetZoom       float64
	placedPress       bool
	terrain           terrainDrag
	perf              perfState
	thumbsFor         *image.RGBA
	thumbs            []paint.ImageOp
	assocStatus       string
	assocFailed       bool
	shot              screenshotOptions
	ref               scriptReference
	scriptFolders     []string
	npcScroll         int
	library           []libraryEntry
	libraryAt         time.Time
	paletteArea       ui.PointerArea
	canvasArea        ui.PointerArea
	leftSplitter      ui.ButtonState
	rightSplitter     ui.ButtonState
	leftWidth         int
	rightWidth        int
	status            string
	hoverTileX        int
	hoverTileY        int
	hoverTileOK       bool
	painting          bool
	panning           bool
	panStart          image.Point
	panBaseX          int
	panBaseY          int
	selecting         bool
	pendingSel        bool
	pendingSelX       int
	pendingSelY       int
	pendingMouse      image.Point
	selection         level.Selection
	movingSel         bool
	moveStartX        int
	moveStartY        int
	moveSelX1         int
	moveSelY1         int
	moveSelX2         int
	moveSelY2         int
	moveTiles         []int
	moveW             int
	moveH             int
	resizingSel       bool
	resizeHandle      int
	resizeStartTX     int
	resizeStartTY     int
	resizeSelX1       int
	resizeSelY1       int
	resizeSelX2       int
	resizeSelY2       int
	resizeOrig        []int
	resizeOW          int
	resizeOH          int
	lastPaintX        int
	lastPaintY        int
	zoomSlider        ui.SliderState
	tilesetZoomSlider ui.SliderState
	brushWSlider      ui.SliderState
	brushHSlider      ui.SliderState
	layerInput        ui.InputState

	showAbout      bool
	aboutTab       int
	aboutScroll    ui.ScrollState
	showSettings   bool
	cssEditor      *gvcode.Editor
	cssHighlighted string
	update         *updateDialog
	skipUpdate     string
	tsDlg          *tilesetDialog
	tilesetOrder   []string
	customCSS      string
	settingsTab    int
	showOpen       bool
	showDefaults   bool
	showNewFile    bool
	newCounter     int
	defaultScroll  ui.ScrollState
	defaultMax     int
	defaultArea    image.Rectangle
	debugMax       int
	debugScroll    int
	wheelX, wheelY int
	wheelDy        float64
	defaultTab     int
	openTab        int

	dropdownID          string
	dropdownPos         image.Rectangle
	dropdownFrame       int
	dropdownSeen        string
	dropdownTrig        []image.Rectangle
	dropdownItems       []string
	dropdownSel         int
	dropdownPick        func(int)
	focusOnce           bool
	openScroll          ui.ScrollState
	openMax             int
	openArea            image.Rectangle
	openSelected        int
	layersScroll        ui.ScrollState
	layersMax           int
	layersArea          image.Rectangle
	showSaveAs          bool
	showPlayer          bool
	showConfirm         bool
	confirmClear        bool
	confirmClearChecked bool
	confirmMsg          string
	confirmYes          func()
	showParticleExp     bool
	peFormat            int
	peFPS               int
	peBgCanvas          bool
	peCrop              bool
	peBusy              bool
	peStatus            string
	webmTarget          int
	showGaniDefault     bool
	showGaniImport      bool
	colorDlg            *colorDialog
	colorSeed           int
	ganiImportScroll    ui.ScrollState
	showGaniImages      bool
	ganiImageScroll     ui.ScrollState
	showGaniExport      bool
	geFormat            int
	geScale             int
	gePad               int
	geDir               int
	geBg                int
	geLoop              bool
	geCrop              bool
	geStatus            string
	geBusy              bool
	gdKey               ui.InputState
	gdValue             ui.InputState
	gdNew               bool
	player              playerSettings
	playerBackup        playerSettings
	settingsKBScroll    ui.ScrollState
	saveName            ui.InputState
	savePath            string

	showObject  bool
	objIndex    int
	objInputs   map[string]*ui.InputState
	objSign     widget.Editor
	objSignInit bool
	npcModal    *npcModalState
	linkPick    *linkPickState

	showGmap bool
	gmapName ui.InputState

	chatFontSize          int
	nickFontSize          int
	uiFont                string
	uiFontStyle           int
	uiFontSize            int
	uiScale               int
	playFlowers           bool
	objectPickup          bool
	selBorderColor        color.NRGBA
	selBorderWidth        int
	selBorderOpacity      int
	swapKeys              bool
	pixelPerfect          bool
	ganiGuides            bool
	gifAnimations         bool
	lightEffects          bool
	showPlaceholders      bool
	timelinePreviews      bool
	settingsGeneralScroll ui.ScrollState
	settingsGeneralMax    int
	settingSliders        map[string]*ui.SliderState
	tileTranslucency      int
	zoomSpeed             int
	showGrid              bool
	snapGrid              bool
	autosave              bool
	fadeLayers            bool
	showMinimap           bool
	nickSlider            ui.SliderState
	keybinds              []keybindRow
	keybindCapture        string

	filterNPCs  bool
	filterLinks bool
	filterSigns bool
	visNPCs     bool
	visChars    bool
	visLinks    bool
	visSigns    bool
	visLayer0   bool
	visLayer1   bool
	visLayer2   bool

	menu      string
	menuRect  image.Rectangle
	menuState ui.ButtonState
	menuFrame int
	menuSeen  string
	menuTrig  []image.Rectangle

	lastFrame     time.Time
	frameNo       int
	frameMs       float64
	themeName     string
	voidColor     color.NRGBA
	codeScheme    string
	maximized     bool
	tool          toolState
	ganiClipboard *gani.Sprite
	movieGanis    map[string]*gani.Animation

	playMode                          bool
	playBypass                        bool
	playingLevel                      *level.Editor
	playX, playY                      float64
	playDir                           int
	playStart                         time.Time
	playMoving                        bool
	playNickTimer                     float64
	playZoom                          int
	playShowGrid                      bool
	playSnap                          bool
	playIdle, playWalk                *gani.Animation
	playAnim                          *gani.Animation
	playAnimStart                     time.Time
	keyLeft, keyRight, keyUp, keyDown bool

	playGaniCache    map[string]*gani.Animation
	playGani         string
	playFrame        int
	playFrameTimer   float64
	playNoclip       bool
	playAttackTimer  float64
	playGrabbing     bool
	playGrabDir      int
	keyGrab          bool
	playPushTime     float64
	playPushHold     float64
	playPushing      bool
	playCarrying     string
	playHidden       bool
	playHiddenType   string
	playSignLines    []string
	playSignPage     int
	playSignOpen     bool
	playSignLock     bool
	playMoveWasDown  bool
	playTouchTimer   float64
	playNPCLock      int
	playChatOpen     bool
	playChatText     string
	playChatHistory  []string
	playChatIdx      int
	playChatMsg      string
	playChatTimer    float64
	playFreezeTimer  float64
	playLifts        []playLift
	sessionSaved     []byte
	sessionAt        time.Time
	sessionTabs      int
	sessionActive    int
	sessionPlaying   bool
	resumePlay       bool
	playThrows       []playThrown
	playLeaps        []playLeap
	playFlowersTime  float64
	playMouseTile    bool
	playColDebug     bool
	levelKeys        map[string]string
	playLinkActive   map[int]bool
	playWarpCooldown float64
	playTouchCount   int
	playTouchBlocked string
	ganiScrollDebug  int
	ganiScrollDebug2 int

	winW, winH   int
	resizeArea   map[string]*ui.PointerArea
	settingsPath string

	clipboard        *tileClip
	pasteActive      bool
	selectedObjects  map[int]bool
	objClipboard     []levelfmt.Object
	objClipOX        float64
	objClipOY        float64
	objDragActive    bool
	objDragAnchor    int
	objDragOff       [2]float64
	objDragStart     map[int][2]float64
	objDragMoved     bool
	objDragPress     image.Point
	objectDrag       string
	objectDragMoved  bool
	objectSel        string
	tileObjs         level.TileObjectSet
	tileGroups       []string
	tileNames        map[string][]string
	tileBuiltin      map[string]bool
	tileObjInit      bool
	tilesets         map[string][]byte
	tileGroup        int
	tileObjName      string
	tileDlg          int
	tileDlgName      ui.InputState
	pendingBuiltin   string
	pendingClone     levelfmt.Object
	selectedObject   int
	canvasConsumed   bool
	canvasRect       image.Rectangle
	paletteSel       image.Rectangle
	paletteDragStart image.Point
	paletteDragPos   image.Point
	paletteRect      image.Rectangle
	paletteKeep      image.Rectangle
	paletteDragging  bool
	paletteDragFrom  bool
	paletteDragMoved bool
	stampArmed       bool
	stamping         bool
	floatEd          *level.Editor

	quit     bool
	explorer *explorer.Explorer
	uiQueue  chan func()
	mu       sync.Mutex
	mcp      mcpHost

	lastMetric unit.Metric
}

// Lock holds the application state while a frame is built and presented.
func (a *App) Lock() { a.mu.Lock() }

// Unlock releases the application state.
func (a *App) Unlock() { a.mu.Unlock() }

// New constructs the application and opens the default level.
func New(w *app.Window) *App {
	a := &App{
		win:              w,
		theme:            &theme.Default,
		metrics:          theme.MetricsDefault,
		fonts:            ui.FontsDefault(),
		btn:              map[string]*ui.ButtonState{},
		areas:            map[string]*ui.PointerArea{},
		inputs:           map[string]*ui.InputState{},
		resizeArea:       map[string]*ui.PointerArea{},
		objInputs:        map[string]*ui.InputState{},
		rightTab:         0,
		tilesetZoom:      2,
		leftWidth:        250,
		rightWidth:       300,
		themeName:        theme.Default.Name,
		voidColor:        color.NRGBA{A: 255},
		codeScheme:       "Default",
		status:           "",
		newCounter:       2,
		selectedObject:   -1,
		player:           defaultPlayerSettings(),
		maximized:        false,
		selBorderColor:   color.NRGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff},
		selBorderWidth:   2,
		selBorderOpacity: 100,
		pixelPerfect:     true,
		ganiGuides:       true,
		gifAnimations:    true,
		lightEffects:     true,
		showPlaceholders: true,
		timelinePreviews: true,
	}
	a.tabBar.DragFrom = -1
	ed := level.New()
	ed.Zoom = 2
	ed.CenterPending = true
	a.docs = []*Doc{{Kind: KindLevel, Title: "new 1.nw", Level: ed}}
	a.active = 0
	a.openSelected = -1
	a.initDefaults()
	a.loadSettings()
	a.restoreSession()
	if a.win != nil && runtime.GOOS != "js" {
		a.checkUpdate(false, 3*time.Second)
	}
	currentApp = a
	return a
}

// currentApp is used by the browser keyboard bridge.
var currentApp *App

// ShouldAnimate reports whether the main loop must redraw continuously.
func (a *App) ShouldAnimate() bool {
	if a.playMode {
		return true
	}
	if a.active >= 0 && a.active < len(a.docs) {
		d := a.docs[a.active]
		if d.Kind == KindParticle {
			return true
		}
		if d.Kind == KindGani && d.GV != nil && d.GV.playing {
			return true
		}
	}
	return false
}

// Window returns the platform window.
func (a *App) Window() *app.Window { return a.win }

// OpenPath opens a level or animation from disk as a new document.
func (a *App) OpenPath(path string) error {
	if i := slices.IndexFunc(a.docs, func(d *Doc) bool { return d.GaniPath == path || d.Level != nil && d.Level.Path == path }); path != "" && i >= 0 {
		a.active = i
		return nil
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".gani" {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return a.openGani(filepath.Base(path), data, path)
	}
	ed, err := level.Open(path)
	if err != nil {
		return err
	}
	ed.CenterView(1100, 700)
	a.addLevelTab(ed)
	return nil
}

func (a *App) activeLevel() *level.Editor {
	if a.active < 0 || a.active >= len(a.docs) {
		return nil
	}
	return a.docs[a.active].Level
}

func (a *App) bs(id string) *ui.ButtonState {
	if b, ok := a.btn[id]; ok {
		return b
	}
	b := &ui.ButtonState{Name: id}
	a.btn[id] = b
	return b
}

func (a *App) input(id string) *ui.InputState {
	if in, ok := a.inputs[id]; ok {
		return in
	}
	in := &ui.InputState{}
	a.inputs[id] = in
	return in
}

func (a *App) icon(name string, col color.NRGBA) image.Image {
	if img, err := assets.Image("icons/" + name + ".png"); err == nil {
		return img
	}
	if img := assets.IconTinted(name, 64, col); img != nil {
		return img
	}
	return nil
}

func (a *App) area(id string) *ui.PointerArea {
	if ar, ok := a.areas[id]; ok {
		return ar
	}
	ar := &ui.PointerArea{}
	a.areas[id] = ar
	return ar
}

// Layout draws one frame.
func (a *App) Layout(gtx layout.Context) {
	frameStart := time.Now()
	a.frameNo++
	a.processUIQueue()
	ui.ResetDebugRects()
	a.menuTrig = a.menuTrig[:0]
	a.dropdownTrig = a.dropdownTrig[:0]
	if a.dropdownID == "" {
		a.dropdownSeen = ""
	}
	if a.menu == "" {
		a.menuSeen = ""
	}
	event.Op(gtx.Ops, a)
	if !a.focusOnce {
		a.focusOnce = true
		gtx.Execute(key.FocusCmd{Tag: a})
		gtx.Execute(key.SoftKeyboardCmd{Show: true})
	}
	a.lastMetric = gtx.Metric
	if a.uiScale > 0 && a.uiScale != 100 {
		m := gtx.Metric
		f := float32(a.uiScale) / 100
		m.PxPerDp *= f
		m.PxPerSp *= f
		gtx.Metric = m
	}
	a.handleKeys(gtx)
	a.lastFrame = gtx.Now
	c := &ui.Context{
		Gtx:        gtx,
		Th:         a.theme,
		Metrics:    a.metrics,
		Fonts:      a.fonts,
		Invalidate: a.win.Invalidate,
	}
	windowRect := image.Rect(0, 0, gtx.Constraints.Max.X, gtx.Constraints.Max.Y)
	a.winW, a.winH = windowRect.Dx(), windowRect.Dy()
	defer a.finishSessionFrame(gtx.Now)
	ui.Fill(gtx.Ops, windowRect, a.theme.WindowBg)
	a.syncTitle()
	titleH := 0
	if runtime.GOOS != "js" {
		titleH = gtx.Metric.Dp(unit.Dp(a.metrics.TitleBarHeight))
		ui.MarkRect("titlebar", image.Rect(0, 0, windowRect.Max.X, titleH))
		a.drawTitleBar(c, image.Rect(0, 0, windowRect.Max.X, titleH))
	}
	body := image.Rect(0, titleH, windowRect.Max.X, windowRect.Max.Y)

	drawDoc := func(c *ui.Context) {
		if len(a.docs) == 0 {
			barH := c.Gtx.Metric.Dp(unit.Dp(52))
			a.drawMainToolbar(c, image.Rect(body.Min.X, body.Min.Y, body.Max.X, body.Min.Y+barH))
			a.drawEmpty(c, image.Rect(body.Min.X, body.Min.Y+barH, body.Max.X, body.Max.Y))
		} else if a.playMode && !(a.playBypass && a.activeLevel() == a.playingLevel) {
			y := body.Min.Y
			barH := c.Gtx.Metric.Dp(unit.Dp(52))
			tabH := c.Gtx.Metric.Dp(unit.Dp(32))
			a.drawMainToolbar(c, image.Rect(body.Min.X, y, body.Max.X, y+barH))
			y += barH
			a.drawDocTabs(c, image.Rect(body.Min.X, y, body.Max.X, y+tabH))
			y += tabH
			a.drawPlay(c, image.Rect(body.Min.X, y, body.Max.X, body.Max.Y))
		} else if a.docs[a.active].Kind == KindLevel {
			a.drawLevel(c, body)
		} else if a.docs[a.active].Kind == KindGani {
			a.drawGani(c, body)
		} else if a.docs[a.active].Kind == KindScript {
			a.drawScript(c, body)
		} else {
			y := body.Min.Y
			barH := c.Gtx.Metric.Dp(unit.Dp(52))
			tabH := c.Gtx.Metric.Dp(unit.Dp(32))
			a.drawMainToolbar(c, image.Rect(body.Min.X, y, body.Max.X, y+barH))
			y += barH
			a.drawDocTabs(c, image.Rect(body.Min.X, y, body.Max.X, y+tabH))
			y += tabH
			a.drawUtility(c, image.Rect(body.Min.X, y, body.Max.X, body.Max.Y), a.docs[a.active])
		}
	}
	drawDoc(c)
	if a.tabBar.DragActive {
		a.captureTabPreview(c, windowRect.Max, drawDoc)
	} else {
		a.tabSnap = tabSnapshot{}
	}

	if a.playMode {
		a.drawPlayOverlays(c, windowRect)
	}
	a.drawOverlays(c, windowRect)
	a.drawUpdateDialog(c, windowRect)
	a.drawReference(c, body)
	a.drawTabDragPreview(c)
	a.handleResize(c, windowRect)
	a.drawPaletteGhost(c, windowRect)
	c.DrawTooltip(windowRect)
	a.drawPerfOverlay(c, windowRect)
	a.frameMs = float64(time.Since(frameStart).Microseconds()) / 1000
	a.perf.record(frameStart, a.frameMs)
}

func (a *App) drawEmpty(c *ui.Context, r image.Rectangle) {
	ui.Fill(c.Ops(), r, c.Th.WindowBg)
	box := centered(r, c.Gtx.Metric.Dp(unit.Dp(420)), c.Gtx.Metric.Dp(unit.Dp(190)))
	ui.Fill(c.Ops(), box, c.Th.Panel)
	ui.Stroke(c.Ops(), box, 2, c.Th.Border)
	c.Text(image.Rect(box.Min.X, box.Min.Y+24, box.Max.X, box.Min.Y+56), "No documents open", 20, c.Th.TextDim, ui.AlignCenter)
	bw := c.Gtx.Metric.Dp(unit.Dp(150))
	bh := c.Gtx.Metric.Dp(unit.Dp(32))
	if c.Button(a.bs("emptyNew"), image.Rect(box.Min.X+30, box.Min.Y+90, box.Min.X+30+bw, box.Min.Y+90+bh), "New Level", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		n := level.New()
		n.CenterView(900, 620)
		a.addLevelTab(n)
	}
	if c.Button(a.bs("emptyOpen"), image.Rect(box.Max.X-30-bw, box.Min.Y+90, box.Max.X-30, box.Min.Y+90+bh), "Open Default", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		a.showDefaults = true
		a.defaultTab = 1
	}
}

// drawTitleBar draws the 32px custom Wails-style chrome.
func (a *App) drawTitleBar(c *ui.Context, r image.Rectangle) {
	ui.Fill(c.Ops(), r, a.theme.TitleBar)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), a.theme.TitleBorder)

	// Window controls on the right.
	ww := c.Gtx.Metric.Dp(unit.Dp(a.metrics.WinButtonWidth))
	x := r.Max.X
	closeR := image.Rect(x-ww, r.Min.Y, x, r.Max.Y)
	x -= ww
	maxR := image.Rect(x-ww, r.Min.Y, x, r.Max.Y)
	x -= ww
	minR := image.Rect(x-ww, r.Min.Y, x, r.Max.Y)
	x -= ww

	titleInk, titleHover := color.NRGBA{R: 0x9a, G: 0x9a, B: 0x9e, A: 0xff}, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3e, A: 0xff}
	hoverInk, white := color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	control := func(id string, br image.Rectangle, hover, over color.NRGBA, glyph func(f32.Point, color.NRGBA)) bool {
		ui.MarkRect(id, br)
		info, register := a.area(id).Update(c.Gtx, br, pointer.CursorPointer)
		ink := titleInk
		if info.Hover {
			ui.Fill(c.Ops(), br, hover)
			ink = over
		}
		glyph(f32.Pt(float32(br.Min.X+(br.Dx()-12)/2), float32(br.Min.Y+(br.Dy()-12)/2)), ink)
		register()
		return info.Clicked
	}
	strokes := func(p f32.Point, ink color.NRGBA, width float32, lines ...[]f32.Point) {
		var path clip.Path
		path.Begin(c.Ops())
		for _, line := range lines {
			path.MoveTo(line[0].Mul(1.2).Add(p))
			for _, point := range line[1:] {
				path.LineTo(point.Mul(1.2).Add(p))
			}
		}
		paint.FillShape(c.Ops(), ink, clip.Stroke{Path: path.End(), Width: width}.Op())
	}
	if control("winClose", closeR, color.NRGBA{R: 0xc4, G: 0x2b, B: 0x1c, A: 0xff}, white, func(p f32.Point, ink color.NRGBA) {
		strokes(p, ink, 1.44, []f32.Point{{X: 1, Y: 1}, {X: 9, Y: 9}}, []f32.Point{{X: 9, Y: 1}, {X: 1, Y: 9}})
	}) {
		a.win.Perform(system.ActionClose)
	}
	if control("winMax", maxR, titleHover, hoverInk, func(p f32.Point, ink color.NRGBA) {
		strokes(p, ink, 1.2, []f32.Point{{X: 0.5, Y: 0.5}, {X: 9.5, Y: 0.5}, {X: 9.5, Y: 9.5}, {X: 0.5, Y: 9.5}, {X: 0.5, Y: 0.5}, {X: 9.5, Y: 0.5}})
	}) {
		a.toggleMaximize()
	}
	if control("winMin", minR, titleHover, hoverInk, func(p f32.Point, ink color.NRGBA) {
		strokes(p, ink, 1.2, []f32.Point{{X: 0, Y: 5}, {X: 10, Y: 5}})
	}) {
		a.win.Perform(system.ActionMinimize)
	}

	tools := append(append(a.utilityButtons(), a.mcpButtons()...), utilBtn{"tbAbout", a.icon("circle-question", titleInk), "About GSuite", 16, true, a.toggleAbout})
	for i := len(tools) - 1; i >= 0; i-- {
		t := tools[i]
		bw := map[string]int{"tbBeautify": 31, "tbMcp": 36, "tbAbout": 41}[t.id]
		if bw == 0 {
			bw = 39
		}
		bw = c.Gtx.Metric.Dp(unit.Dp(bw))
		br := image.Rect(x-bw, r.Min.Y, x, r.Max.Y-1)
		x -= bw
		ui.MarkRect("titlebar:"+t.id, br)
		info, register := a.area("title:"+t.id).Update(c.Gtx, br, pointer.CursorPointer)
		if t.id == "tbReference" {
			t.icon = a.icon("book-outline", titleInk)
		}
		if info.Hover {
			if t.id == "tbReference" {
				t.icon = a.icon("book-outline", hoverInk)
			}
			ui.Fill(c.Ops(), br, titleHover)
			if !info.Pressed && !info.Clicked {
				ui.Tooltip(t.tip, a.area("title:"+t.id).LastPos())
			}
			if t.id == "tbAbout" {
				t.icon = a.icon("circle-question", hoverInk)
			}
		}
		ui.Fill(c.Ops(), image.Rect(br.Max.X-1, br.Min.Y, br.Max.X, br.Max.Y), color.NRGBA{R: 0x2a, G: 0x2a, B: 0x2a, A: 0xff})
		size := map[string]int{"tbParticle": 19, "tbLevelGen": 19, "tbShapes": 18, "tbMcp": 15, "tbAbout": 16}[t.id]
		if size == 0 {
			size = 14
		}
		is := c.Gtx.Metric.Dp(unit.Dp(size))
		ir := image.Rect(0, 0, is, is).Add(image.Pt(br.Min.X+(br.Dx()-is)/2, br.Min.Y+(br.Dy()-is)/2))
		if t.smooth {
			ui.DrawIconSmooth(c.Ops(), t.icon, ir)
		} else {
			ui.DrawIcon(c.Ops(), t.icon, ir)
		}
		register()
		if info.Clicked {
			t.act()
		}
	}

	// Title, centred as a tight logo+word group.
	title := a.shownTitle
	tw := c.Fonts.Measure(c.Gtx, title, c.Metrics.TitleSize, c.Metrics.FontName, 1<<20, ui.AlignStart).X
	th := c.Fonts.Measure(c.Gtx, title, c.Metrics.TitleSize, c.Metrics.FontName, 1<<20, ui.AlignStart).Y
	const titleIcon = 24
	const titleGap = 6
	groupW := titleIcon + titleGap + tw
	start := r.Min.X + (r.Dx()-groupW)/2
	iconY := r.Min.Y + (r.Dy()-titleIcon)/2
	ui.DrawImage(c.Ops(), assets.Favicon(), image.Rect(start, iconY, start+titleIcon, iconY+titleIcon), true)
	textY := r.Min.Y + (r.Dy()-th)/2 + 1
	tr := image.Rect(start+titleIcon+titleGap, textY, start+titleIcon+titleGap+tw+2, textY+th+2)
	c.Text(tr, title, c.Metrics.TitleSize, a.theme.TitleText, ui.AlignStart)

	// Drag region across the remaining title bar.
	drag := image.Rect(r.Min.X, r.Min.Y, x, r.Max.Y)
	info, register := a.area("titleDrag").Update(c.Gtx, drag, pointer.CursorDefault)
	_ = info
	register()
	func() {
		defer clip.Rect(drag).Push(c.Ops()).Pop()
		system.ActionInputOp(system.ActionMove).Add(c.Ops())
	}()
}

const collabVisible = false

type utilBtn struct {
	id     string
	icon   image.Image
	tip    string
	size   int
	smooth bool
	act    func()
}

func (a *App) utilityButtons() []utilBtn {
	white := a.theme.ChromeText
	bitmap := func(name string) image.Image {
		if img, err := assets.Image("icons/" + name + ".png"); err == nil {
			return img
		}
		return a.icon(name, white)
	}
	return []utilBtn{
		{"tbParticle", bitmap("particleemu"), "Particle Emulator", 20, false, func() { a.openUtility(KindParticle, "Particle Emulator") }},
		{"tbLevelGen", bitmap("levelgen"), "Level Generator", 20, false, func() { a.openUtility(KindLevelGen, "Level Generator") }},
		{"tbShapes", bitmap("setshape"), "Setshape2 Editor", 20, false, func() { a.openUtility(KindSetshape, "Setshape2") }},
		{"tbGmap", bitmap("gmapgen"), "Gmap Generator", 20, false, func() { a.closeModals(); a.showGmap = true }},
		{"tbBeautify", a.icon("code", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}), "Code Beautify", 14, true, func() { a.openUtility(KindBeautify, "Code Beautify") }},
		{"tbReference", a.icon("book-outline", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}), "GScript Reference", 14, true, a.openReference},
	}
}

func (a *App) toggleAbout() {
	was := a.showAbout
	a.closeModals()
	a.showAbout = !was
}

func (a *App) toggleMaximize() {
	if a.maximized {
		a.win.Perform(system.ActionUnmaximize)
		a.maximized = false
	} else {
		a.win.Perform(system.ActionMaximize)
		a.maximized = true
	}
}

func (a *App) openUtility(k Kind, title string) {
	for i, d := range a.docs {
		if d.Kind == k {
			a.active = i
			return
		}
	}
	a.docs = append(a.docs, &Doc{Kind: k, Title: title})
	a.active = len(a.docs) - 1
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *App) drawUtility(c *ui.Context, r image.Rectangle, d *Doc) {
	ui.Fill(c.Ops(), r, a.theme.WindowBg)
	switch d.Kind {
	case KindParticle:
		a.drawParticlePlaceholder(c, r)
	case KindLevelGen:
		a.drawLevelGen(c, r)
	case KindGmapGen:
		a.drawGmapGen(c, r)
	case KindSetshape:
		a.drawSetshape(c, r)
	case KindBeautify:
		a.drawBeautify(c, r)
	default:
		c.Text(image.Rect(r.Min.X, r.Min.Y+40, r.Max.X, r.Min.Y+80), d.Title, 16, c.Th.Text, ui.AlignCenter)
	}
}

// drawOverlays draws modal dialogs and menus on top of everything.
func (a *App) drawOverlays(c *ui.Context, window image.Rectangle) {
	a.syncTitle()
	titleH := 0
	if runtime.GOOS != "js" {
		titleH = c.Gtx.Metric.Dp(unit.Dp(a.metrics.TitleBarHeight))
	}
	body := image.Rect(window.Min.X, window.Min.Y+titleH, window.Max.X, window.Max.Y)
	if a.showAbout {
		a.drawAbout(c, body)
	}
	if a.showSettings {
		a.drawSettings(c, body)
	}
	if a.showNewFile {
		a.drawNewFile(c, body)
	}
	if a.showDefaults {
		a.drawOpenDefault(c, body)
	}
	if a.showOpen {
		a.drawOpenDialog(c, body)
	}
	if a.showSaveAs {
		a.drawSaveAs(c, body)
	}
	if a.showObject {
		a.drawObjectDialog(c, body)
	}
	if a.shot.open {
		a.drawScreenshotDialog(c, body)
	}
	a.drawMCP(c, body)
	if a.npcModal != nil {
		a.drawNPCDialog(c, body)
	}
	if a.tileDlg != tileDlgNone {
		a.drawTileObjectDialog(c, body)
	}
	if a.showGmap {
		a.drawGmapDialog(c, body)
	}
	a.drawTilesetDialog(c, body)
	if a.cssEditor != nil {
		a.drawCSSDialog(c, body)
	}
	if a.showPlayer {
		a.drawPlayerSettings(c, body)
	}
	if a.showConfirm {
		a.drawConfirm(c, body)
	}
	if a.showParticleExp {
		a.drawParticleExport(c, body)
	}
	if a.showGaniDefault {
		a.drawGaniDefaultDialog(c, body)
	}
	if a.colorDlg != nil {
		defer a.drawColorDialog(c, body)
	}
	if a.showGaniImport {
		a.drawGaniImport(c, body)
	}
	if a.showGaniImages {
		a.drawGaniImages(c, body)
	}
	if a.showGaniExport {
		a.drawGaniExport(c, body)
	}
	if a.menu != "" {
		a.drawMenu(c, body)
	}
	a.drawDropdownOverlay(c, body)
	a.drawLinkHelper(c, body)
}

func (a *App) openDocument(d *Doc) {
	a.docs = append(a.docs, d)
	a.active = len(a.docs) - 1
}

func (a *App) closeDoc(i int) {
	if i < 0 || i >= len(a.docs) {
		return
	}
	var activeDoc *Doc
	if a.active >= 0 && a.active < len(a.docs) {
		activeDoc = a.docs[a.active]
	}
	a.mcp.forget(a.docs[i])
	a.docs = slices.Delete(a.docs, i, i+1)
	if len(a.docs) == 0 {
		a.active = -1
		return
	}
	if activeDoc != nil {
		for j, d := range a.docs {
			if d == activeDoc {
				a.active = j
				return
			}
		}
	}
	if a.active >= len(a.docs) {
		a.active = len(a.docs) - 1
	}
}

func (a *App) moveDoc(from, to int) {
	if from < 0 || from >= len(a.docs) || to < 0 || to >= len(a.docs) || from == to {
		return
	}
	var activeDoc *Doc
	if a.active >= 0 && a.active < len(a.docs) {
		activeDoc = a.docs[a.active]
	}
	d := a.docs[from]
	a.docs = append(a.docs[:from], a.docs[from+1:]...)
	if to > len(a.docs) {
		to = len(a.docs)
	}
	a.docs = append(a.docs, nil)
	copy(a.docs[to+1:], a.docs[to:])
	a.docs[to] = d
	if activeDoc != nil {
		for j, doc := range a.docs {
			if doc == activeDoc {
				a.active = j
				return
			}
		}
	}
}

// CurrentPath returns the working directory or the executable directory.
func CurrentPath() string {
	if dir := assets.Workspace(); dir != "" {
		return dir
	}
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return dir
}

// AddTab appends a tab for a level.
func (a *App) addLevelTab(ed *level.Editor) {
	a.openDocument(&Doc{Kind: KindLevel, Title: ed.Title(), Level: ed})
}

// statusText returns the status bar string.
func (a *App) statusText() string {
	return a.status
}

// filepath helpers used by the dialogs.
func fmtPoint(x, y int) string { return fmt.Sprintf("%d, %d", x, y) }
