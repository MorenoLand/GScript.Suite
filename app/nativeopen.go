package app

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"gioui.org/x/explorer"

	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

// SetExplorer attaches the native file dialog helper. It must be called before
// the first frame and the window events must be forwarded to ListenEvents.
func (a *App) SetExplorer(ex *explorer.Explorer) {
	a.explorer = ex
}

func (a *App) queueUI(f func()) {
	if a.uiQueue == nil {
		a.uiQueue = make(chan func(), 8)
	}
	select {
	case a.uiQueue <- f:
	default:
	}
}

func (a *App) processUIQueue() {
	if a.uiQueue == nil {
		return
	}
	for {
		select {
		case f := <-a.uiQueue:
			f()
		default:
			return
		}
	}
}

// saveBytesNative writes exported bytes through the native save dialog.
func (a *App) saveBytesNative(name string, data []byte) {
	if a.explorer == nil || runtime.GOOS == "js" {
		a.status = "Save dialog unavailable"
		return
	}
	ex := a.explorer
	go func() {
		w, err := ex.CreateFile(name)
		if err != nil || w == nil {
			return
		}
		if _, err := w.Write(data); err != nil {
			w.Close()
			return
		}
		if err := w.Close(); err != nil {
			return
		}
		a.queueUI(func() {
			a.status = "Exported " + name
			a.win.Invalidate()
		})
	}()
}

// nativeSaveAs writes the active document through the operating system save
// dialog. The explorer API exposes a writer rather than a path, so the document
// name is updated and the path is cleared: a later Save reopens the dialog
// instead of silently overwriting an unrelated file.
func (a *App) nativeSaveAs() {
	if a.explorer == nil || runtime.GOOS == "js" {
		a.showSaveAs = true
		a.saveName = ui.InputState{}
		return
	}
	name := "untitled.nw"
	var data []byte
	var ed *level.Editor
	var ganiDoc *Doc
	if an, _, d := a.activeGani(); an != nil && d != nil {
		ganiDoc = d
		name = filepath.Base(d.Title)
		if name == "" || name == "untitled" || strings.HasPrefix(name, "*") {
			name = "untitled.gani"
		}
		if !d.GaniDirty && len(an.Raw) > 0 {
			data = an.Raw
		} else {
			data = an.Encode()
		}
	} else if lv := a.activeLevel(); lv != nil {
		ed = lv
		if lv.Name != "" {
			name = filepath.Base(lv.Name)
		} else if lv.Path != "" {
			name = filepath.Base(lv.Path)
		}
		if strings.HasPrefix(name, "*") {
			name = strings.TrimPrefix(name, "*")
		}
		if name == "" {
			name = "untitled.nw"
		}
		data = lv.Data()
	} else {
		return
	}
	ex := a.explorer
	go func() {
		w, err := ex.CreateFile(name)
		if err != nil || w == nil {
			return
		}
		if _, err := w.Write(data); err != nil {
			w.Close()
			return
		}
		if err := w.Close(); err != nil {
			return
		}
		base := filepath.Base(name)
		a.queueUI(func() {
			if ed != nil {
				ed.Name = base
				ed.Path = ""
				ed.Dirty = false
				a.syncDocTitles()
			}
			if ganiDoc != nil {
				ganiDoc.Title = base
				ganiDoc.GaniPath = ""
				ganiDoc.GaniDirty = true
			}
			a.status = "Saved " + base
			a.showSaveAs = false
		})
	}()
}

type pickedFile struct {
	name string
	data []byte
}

func (a *App) openFileData(name, path string, data []byte) {
	ext := strings.ToLower(filepath.Ext(name))
	a.showOpen = false
	a.showDefaults = false
	if path != "" && slices.Contains([]string{".nw", ".graal", ".zelda", ".gmap", ".gani"}, ext) {
		opened := len(a.docs)
		if err := a.OpenPath(path); err != nil {
			a.status = "Open failed: " + err.Error()
			return
		}
		if ed := a.activeLevel(); ed != nil && len(a.docs) > opened {
			ed.Zoom, ed.CenterPending = 2, true
		}
		a.status = "Opened " + name
		return
	}
	if ext == ".gani" {
		if err := a.openGani(name, data, ""); err == nil {
			a.status = "Opened " + name
		}
		return
	}
	if ed, err := level.LoadData(data, name); err == nil {
		ed.Zoom = 2
		ed.CenterPending = true
		a.addLevelTab(ed)
		a.status = "Opened " + name
		return
	}
	// Fall back to plain gani parsing for extensionless files.
	if an, err := gani.Parse(data); err == nil {
		a.openDocument(&Doc{Kind: KindGani, Title: name, Gani: an, GV: newGaniView()})
		a.status = "Opened " + name
	}
}

// openNativeFile shows the operating system or browser file picker and opens the chosen
// level, gani or script/object file in a new tab.
func (a *App) openNativeFile() {
	if runtime.GOOS == "js" {
		pickFiles(".nw,.gmap,.graal,.zelda,.gani", true, func(files []pickedFile) {
			a.queueUI(func() {
				for _, f := range files {
					a.openFileData(f.name, "", f.data)
				}
			})
			a.win.Invalidate()
		})
		return
	}
	if a.explorer == nil {
		a.showOpen = true
		a.openTab = 1
		return
	}
	ex := a.explorer
	go func() {
		rc, err := chooseFile(ex, ".nw", ".graal", ".zelda", ".gmap", ".gani", ".npc", ".txt")
		if err != nil || rc == nil {
			return
		}
		name, path := "opened", ""
		if f, ok := rc.(interface{ Name() string }); ok {
			name = filepath.Base(f.Name())
		}
		if f, ok := rc.(*os.File); ok {
			path = f.Name()
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return
		}
		a.queueUI(func() { a.openFileData(name, path, data) })
	}()
}
