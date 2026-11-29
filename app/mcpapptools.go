//go:build !js

package app

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/mcp"
	"github.com/MorenoLand/GScript.Suite2/script"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func (a *App) registerAppTools(r *mcp.Registry) {
	a.registerShellTools(r)
	a.registerFileTools(r)
	a.registerScriptTools(r)
	a.registerCheckTools(r)
	a.registerSettingsTools(r)
	a.registerShapeTools(r)
	a.registerGaniTools(r)
	a.registerRemoteTools(r)
	a.registerLevelTools(r)
}

type mcpTab struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Active  bool   `json:"active"`
	Unsaved bool   `json:"unsaved"`
}

var mcpTabTypes = map[Kind]string{KindLevel: "level", KindGani: "gani", KindParticle: "particleemu", KindLevelGen: "levelgen", KindGmapGen: "gmapgen", KindSetshape: "setshape", KindBeautify: "beautify", KindScript: "script"}

func (h *mcpHost) forget(d *Doc) { delete(h.ids, d) }

func (a *App) mcpDocID(d *Doc) string {
	if a.mcp.ids == nil {
		a.mcp.ids = map[*Doc]string{}
	}
	if id, ok := a.mcp.ids[d]; ok {
		return id
	}
	a.mcp.nextID++
	a.mcp.ids[d] = "tab-" + strconv.Itoa(a.mcp.nextID)
	return a.mcp.ids[d]
}

func mcpDocUnsaved(d *Doc) bool {
	switch d.Kind {
	case KindLevel:
		return d.Level != nil && d.Level.Dirty
	case KindGani:
		return d.GaniDirty
	case KindScript:
		return d.Script != nil && d.Script.dirty
	}
	return false
}

func (a *App) mcpTabs() []mcpTab {
	out := []mcpTab{}
	for i, d := range a.docs {
		out = append(out, mcpTab{a.mcpDocID(d), mcpTabTypes[d.Kind], mcpDocName(d), i == a.active, mcpDocUnsaved(d)})
	}
	return out
}

func mcpDocName(d *Doc) string { return strings.TrimPrefix(d.Title, "*") }

func (a *App) mcpFindTab(ref string) (int, error) {
	for _, match := range []func(*Doc) bool{
		func(d *Doc) bool { return a.mcpDocID(d) == ref },
		func(d *Doc) bool { return strings.EqualFold(mcpDocName(d), ref) },
		func(d *Doc) bool { return mcpTabTypes[d.Kind] == strings.ToLower(ref) },
	} {
		if i := slices.IndexFunc(a.docs, match); i >= 0 {
			return i, nil
		}
	}
	var open []string
	for _, t := range a.mcpTabs() {
		open = append(open, fmt.Sprintf("%s (%s: %s)", t.ID, t.Type, t.Name))
	}
	if len(open) == 0 {
		open = []string{"none"}
	}
	return 0, mcp.Failf("No tab matches %q. Open tabs: %s", ref, strings.Join(open, ", "))
}

func mcpDocumentsDir() (string, string) {
	home, _ := os.UserHomeDir()
	documents := ""
	if home != "" {
		documents = filepath.Join(home, "Documents")
		if info, err := os.Stat(documents); err != nil || !info.IsDir() {
			documents = home
		}
	}
	return home, documents
}

func (a *App) renderWindow() (*image.RGBA, error) {
	size := image.Pt(a.winW, a.winH)
	metric := a.lastMetric
	if size.X <= 0 || size.Y <= 0 {
		size = image.Pt(1280, 800)
	}
	if metric.PxPerDp == 0 {
		metric = unit.Metric{PxPerDp: 1, PxPerSp: 1}
	}
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		return nil, err
	}
	defer w.Release()
	var ops op.Ops
	var router input.Router
	a.Layout(layout.Context{Ops: &ops, Metric: metric, Constraints: layout.Exact(size), Now: a.lastFrame, Source: router.Source()})
	if err := w.Frame(&ops); err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rectangle{Max: size})
	return img, w.Screenshot(img)
}

func (a *App) registerShellTools(r *mcp.Registry) {
	r.Tool("app_get_state", func(mcp.Args) (any, error) {
		home, documents := mcpDocumentsDir()
		levels, animations := []map[string]any{}, []map[string]any{}
		for i, d := range a.docs {
			switch {
			case d.Kind == KindLevel && d.Level != nil:
				kind := "level"
				if d.Level.GMap != nil {
					kind = "gmap"
				}
				levels = append(levels, map[string]any{"index": len(levels), "name": mcpDocName(d), "kind": kind, "path": d.Level.Path, "unsaved": d.Level.Dirty, "active": i == a.active, "size": fmt.Sprintf("%dx%d", d.Level.Level.Width, d.Level.Level.Height)})
			case d.Kind == KindGani:
				animations = append(animations, map[string]any{"index": len(animations), "name": d.Title, "path": d.GaniPath, "active": i == a.active})
			}
		}
		return map[string]any{"version": appVersion(), "platform": runtime.GOOS, "desktop": true, "directories": map[string]any{"home": home, "documents": documents, "workspace": CurrentPath()}, "tabs": a.mcpTabs(), "levels": levels, "animations": animations}, nil
	})
	tools := map[string]struct {
		kind  Kind
		title string
		open  string
	}{"level": {KindLevel, "Level Editor", ""}, "gani": {KindGani, "Gani Editor", ""}, "particles": {KindParticle, "ParticleEmu", "Particle Emulator"}, "setshape": {KindSetshape, "Setshape2", "Setshape2"}, "beautify": {KindBeautify, "Code Beautify", "Code Beautify"}, "level_generator": {KindLevelGen, "Level Generator", "Level Generator"}}
	r.Tool("app_open_tool", func(args mcp.Args) (any, error) {
		target := tools[args.Str("tool")]
		if a.active < 0 || a.active >= len(a.docs) || a.docs[a.active].Kind != target.kind {
			found := -1
			for i, d := range a.docs {
				if d.Kind == target.kind {
					found = i
				}
			}
			switch {
			case found >= 0:
				a.active = found
			case target.open != "":
				a.openUtility(target.kind, target.open)
			default:
				first := "level (level_new, level_open)"
				if target.kind == KindGani {
					first = "gani (gani_new, gani_open)"
				}
				return nil, mcp.Failf("No %s tab is open. Create or open a %s first.", target.title, first)
			}
		}
		return map[string]any{"opened": target.title, "tabs": a.mcpTabs()}, nil
	})
	r.Tool("app_switch_tab", func(args mcp.Args) (any, error) {
		i, err := a.mcpFindTab(args.Str("tab"))
		if err != nil {
			return nil, err
		}
		a.active = i
		return map[string]any{"active": map[string]any{"id": a.mcpDocID(a.docs[i]), "type": mcpTabTypes[a.docs[i].Kind], "name": mcpDocName(a.docs[i])}}, nil
	})
	r.Tool("app_close_tab", func(args mcp.Args) (any, error) {
		i, err := a.mcpFindTab(args.Str("tab"))
		if err != nil {
			return nil, err
		}
		name := mcpDocName(a.docs[i])
		if mcpDocUnsaved(a.docs[i]) && !args.Bool("discard_changes") {
			return nil, mcp.Failf("%q has unsaved changes. Save it, or pass discard_changes: true.", name)
		}
		delete(a.mcp.ids, a.docs[i])
		a.closeDoc(i)
		return map[string]any{"closed": name, "tabs": a.mcpTabs()}, nil
	})
	r.Unlocked("app_open_file", func(args mcp.Args) (any, error) {
		target, err := mcpAbsolute(args.Str("path"), "path")
		if err != nil {
			return nil, err
		}
		tool := ""
		switch ext := strings.ToLower(filepath.Ext(target)); ext {
		case ".gani":
			tool = "gani_open"
		case ".nw", ".graal", ".zelda", ".gmap":
			tool = "level_open"
		default:
			return nil, mcp.Failf("GSuite cannot open %s files. Supported: .nw, .graal, .zelda, .gmap, .gani. Use fs_read_file to read other files.", ext)
		}
		return r.Call(tool, mustJSON(map[string]any{"path": target})), nil
	})
	r.Tool("app_screenshot", func(args mcp.Args) (any, error) {
		if a.active < 0 || a.active >= len(a.docs) {
			return nil, mcp.Failf("No tab is open.")
		}
		img, err := a.renderWindow()
		if err != nil {
			return nil, mcp.Failf("The window could not be captured: %v", err)
		}
		d := a.docs[a.active]
		area := img.Bounds()
		if d.Kind == KindLevel && !a.canvasRect.Empty() {
			area = a.canvasRect.Intersect(area)
		} else if v, ok := ui.DebugRects()["gani.center"]; ok && d.Kind == KindGani {
			area = image.Rect(v[0], v[1], v[2], v[3]).Intersect(area)
		}
		shot, err := mcpCanvasImage(img.SubImage(area), args.IntOr("max_size", 1024))
		if err != nil {
			return nil, err
		}
		return mcp.Parts(map[string]any{"tab": d.Title, "type": mcpTabTypes[d.Kind], "width": shot.width, "height": shot.height}, shot.part), nil
	})
	r.Tool("app_dialogs", func(args mcp.Args) (any, error) {
		dialogs := []map[string]string{}
		for _, d := range []struct {
			open bool
			id   string
		}{{a.showAbout, "about"}, {a.showSettings, "settings"}, {a.showOpen, "open"}, {a.showSaveAs, "saveAs"}, {a.showNewFile, "newFile"}, {a.showDefaults, "openDefault"}, {a.showGmap, "gmapGenerator"}, {a.showPlayer, "player"}, {a.showConfirm, "confirm"}, {a.showParticleExp, "particleExport"}, {a.showGaniDefault, "ganiDefault"}, {a.showGaniImport, "ganiImport"}, {a.showGaniImages, "ganiImages"}, {a.showGaniExport, "ganiExport"}, {a.showObject, "levelObject"}, {a.shot.open, "screenshotOptions"}, {a.mcpOpen(), "mcpServer"}, {a.npcModal != nil, "npcEditor"}, {a.cssEditor != nil, "customCSS"}, {a.tsDlg != nil, "tilesets"}, {a.tileDlg != tileDlgNone, "tileObject"}, {a.ref.open, "gscriptReference"}} {
			if d.open {
				text := ""
				if d.id == "confirm" {
					text = a.confirmMsg
				}
				dialogs = append(dialogs, map[string]string{"id": d.id, "text": text})
			}
		}
		dismissed := 0
		if args.Bool("dismiss") {
			dismissed = len(dialogs)
			a.closeModals()
			a.npcModal, a.tileDlg, a.ref.open = nil, tileDlgNone, false
		}
		return map[string]any{"dialogs": dialogs, "dismissed": dismissed}, nil
	})
}

func (a *App) registerFileTools(r *mcp.Registry) {
	stat := func(target string) (os.FileInfo, error) {
		info, err := os.Stat(target)
		if os.IsNotExist(err) {
			return nil, mcp.Failf("No such file: %s", target)
		}
		if err != nil {
			return nil, mcp.Failf("%v", err)
		}
		return info, nil
	}
	file := func(name string, run func(mcp.Args) (any, error)) { r.Unlocked(name, run) }
	file("fs_list_directory", func(args mcp.Args) (any, error) {
		target, err := mcpAbsolute(args.Str("path"), "path")
		if err != nil {
			return nil, err
		}
		list, err := os.ReadDir(target)
		if err != nil {
			return nil, mcp.Failf("Could not list %s: %v", target, err)
		}
		slices.SortStableFunc(list, func(x, y os.DirEntry) int {
			if x.IsDir() != y.IsDir() {
				if x.IsDir() {
					return -1
				}
				return 1
			}
			return strings.Compare(x.Name(), y.Name())
		})
		entries := []map[string]any{}
		for _, e := range list {
			if e.IsDir() {
				entries = append(entries, map[string]any{"name": e.Name(), "type": "directory"})
				continue
			}
			size := int64(0)
			if info, err := e.Info(); err == nil {
				size = info.Size()
			}
			entries = append(entries, map[string]any{"name": e.Name(), "type": "file", "size": size})
		}
		return map[string]any{"path": target, "entries": entries}, nil
	})
	file("fs_read_file", func(args mcp.Args) (any, error) {
		target, err := mcpAbsolute(args.Str("path"), "path")
		if err != nil {
			return nil, err
		}
		info, err := stat(target)
		if err != nil {
			return nil, err
		}
		if info.IsDir() {
			return nil, mcp.Failf("%s is a directory. Use fs_list_directory.", target)
		}
		limit := int64(args.IntOr("max_bytes", 1<<20))
		if info.Size() > limit {
			return nil, mcp.Failf("%s is %d bytes, over max_bytes (%d). Raise max_bytes to read it.", target, info.Size(), limit)
		}
		data, err := os.ReadFile(target)
		if err != nil {
			return nil, mcp.Failf("%v", err)
		}
		if args.Str("encoding") == "base64" {
			return map[string]any{"path": target, "size": len(data), "encoding": "base64", "content": base64.StdEncoding.EncodeToString(data)}, nil
		}
		head := data[:min(len(data), 4096)]
		if bytes.ContainsFunc(head, func(c rune) bool { return c < 9 }) || !utf8.Valid(head) && len(data) <= 4096 {
			return nil, mcp.Failf("%s is a binary file. Read it with encoding: \"base64\", or look at an image with app_view_image.", target)
		}
		return map[string]any{"path": target, "size": len(data), "content": string(data)}, nil
	})
	file("fs_write_file", func(args mcp.Args) (any, error) {
		target, err := mcpAbsolute(args.Str("path"), "path")
		if err != nil {
			return nil, err
		}
		data := []byte(args.Str("content"))
		if args.Str("encoding") == "base64" {
			if data, err = mcpBase64(args.Str("content")); err != nil {
				return nil, err
			}
		}
		if err := mcpWriteFile(target, data); err != nil {
			return nil, err
		}
		return map[string]any{"path": target, "size": len(data)}, nil
	})
	file("fs_search_text", func(args mcp.Args) (any, error) {
		target, err := mcpAbsolute(args.Str("path"), "path")
		if err != nil {
			return nil, err
		}
		limit := args.IntOr("limit", 40)
		matches, err := script.SearchText(target, args.Str("query"), args.Strings("extensions"), limit)
		if err != nil {
			return nil, mcp.Failf("Could not search %s: %v", target, err)
		}
		lines := []map[string]any{}
		for _, m := range matches {
			lines = append(lines, map[string]any{"file": m.Path, "line": m.Line, "text": m.Text})
		}
		return map[string]any{"path": target, "query": args.Str("query"), "matches": len(matches), "limit_reached": len(matches) >= limit, "lines": lines}, nil
	})
	file("fs_make_directory", func(args mcp.Args) (any, error) {
		target, err := mcpAbsolute(args.Str("path"), "path")
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(target, 0o755); err != nil {
			return nil, mcp.Failf("Could not create %s: %v", target, err)
		}
		return map[string]any{"path": target}, nil
	})
	pair := func(args mcp.Args) (string, string, os.FileInfo, error) {
		from, err := mcpAbsolute(args.Str("from"), "from")
		if err != nil {
			return "", "", nil, err
		}
		to, err := mcpAbsolute(args.Str("to"), "to")
		if err != nil {
			return "", "", nil, err
		}
		info, err := stat(from)
		if err == nil && info.IsDir() {
			err = mcp.Failf("%s is a directory", from)
		}
		if err == nil {
			err = os.MkdirAll(filepath.Dir(to), 0o755)
		}
		return from, to, info, err
	}
	copyFile := func(from, to string) error {
		source, err := os.Open(from)
		if err != nil {
			return err
		}
		defer source.Close()
		out, err := os.Create(to)
		if err != nil {
			return err
		}
		if _, err = io.Copy(out, source); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	}
	file("fs_copy_file", func(args mcp.Args) (any, error) {
		from, to, info, err := pair(args)
		if err != nil {
			return nil, err
		}
		if target, e := os.Stat(to); e == nil && os.SameFile(info, target) {
			return nil, mcp.Failf("%s and %s are the same file", from, to)
		}
		if err := copyFile(from, to); err != nil {
			return nil, mcp.Failf("Could not copy %s to %s: %v", from, to, err)
		}
		return map[string]any{"path": to, "size": info.Size()}, nil
	})
	file("fs_move_file", func(args mcp.Args) (any, error) {
		from, to, info, err := pair(args)
		if err != nil {
			return nil, err
		}
		if target, e := os.Stat(to); e == nil && !os.SameFile(info, target) {
			if target.IsDir() || !args.Bool("overwrite") {
				return nil, mcp.Failf("Could not move %s to %s: %s already exists. Pass overwrite: true to replace it.", from, to, to)
			}
		}
		if err := os.Rename(from, to); err != nil {
			if err = copyFile(from, to); err == nil {
				err = os.Remove(from)
			}
			if err != nil {
				return nil, mcp.Failf("Could not move %s to %s: %v", from, to, err)
			}
		}
		return map[string]any{"path": mcpSlash(to), "size": info.Size()}, nil
	})
	file("fs_delete_file", func(args mcp.Args) (any, error) {
		target, err := mcpAbsolute(args.Str("path"), "path")
		if err != nil {
			return nil, err
		}
		info, err := stat(target)
		if err != nil {
			return nil, err
		}
		if info.IsDir() {
			return nil, mcp.Failf("Could not delete %s: it is a directory", target)
		}
		if err := os.Remove(target); err != nil {
			return nil, mcp.Failf("Could not delete %s: %v", target, err)
		}
		return map[string]any{"deleted": mcpSlash(target), "size": info.Size()}, nil
	})
}

func (a *App) registerScriptTools(r *mcp.Registry) {
	var definitions []refFunction
	r.Unlocked("script_reference", func(args mcp.Args) (any, error) {
		if definitions == nil {
			data, err := fetchBytes(referenceAPI)
			if err == nil {
				definitions, err = parseReference(data)
			}
			if err != nil {
				return nil, mcp.Failf("api.gscript.dev could not be reached.")
			}
		}
		scope := args.Str("scope")
		found := slices.DeleteFunc(searchReference(definitions, args.Str("query")), func(f refFunction) bool { return scope != "" && f.Scope != scope })
		list := []refFunction{}
		list = append(list, found[:min(len(found), args.IntOr("limit", 10))]...)
		return map[string]any{"source": "api.gscript.dev", "matches": len(found), "functions": list}, nil
	})
	r.Unlocked("script_examples_search", func(args mcp.Args) (any, error) {
		var folders []string
		if folder := args.Str("folder"); folder != "" {
			target, err := mcpAbsolute(folder, "folder")
			if err != nil {
				return nil, err
			}
			folders = []string{target}
		} else {
			a.Lock()
			folders = slices.Clone(a.scriptFolders)
			a.Unlock()
		}
		if len(folders) == 0 {
			return nil, mcp.Failf("No reference folders are set. Pass folder, or add some in the GScript Reference dialog under \"My folders\".")
		}
		limit := args.IntOr("limit", 20)
		lines, failed := []map[string]any{}, []map[string]string{}
		for _, folder := range folders {
			matches, err := script.SearchWords(folder, strings.Fields(args.Str("query")), nil, limit-len(lines))
			if err != nil {
				failed = append(failed, map[string]string{"folder": folder, "error": err.Error()})
				continue
			}
			for _, m := range matches {
				text := []rune(strings.TrimSpace(m.Text))
				lines = append(lines, map[string]any{"path": m.Path, "line": m.Line, "text": string(text[:min(len(text), 300)])})
			}
			if len(lines) >= limit {
				break
			}
		}
		if len(failed) == len(folders) {
			var why []string
			for _, f := range failed {
				why = append(why, fmt.Sprintf("%s (%s)", f["folder"], f["error"]))
			}
			return nil, mcp.Failf("The folders could not be searched: %s.", strings.Join(why, "; "))
		}
		note := "Unverified examples. Read around a hit with fs_read_file."
		if len(lines) == 0 {
			note = "No line holds every word. Try fewer words."
		}
		out := map[string]any{"searched": folders, "matches": len(lines), "lines": lines, "note": note}
		if len(failed) > 0 {
			out["not_searched"] = failed
		}
		return out, nil
	})
}
