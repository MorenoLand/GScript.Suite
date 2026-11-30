package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MorenoLand/GScript.Suite2/level"
)

type sessionTab struct {
	Kind  Kind    `json:"kind"`
	Title string  `json:"title"`
	Path  string  `json:"path,omitempty"`
	Data  []byte  `json:"data,omitempty"`
	Dirty bool    `json:"dirty,omitempty"`
	Zoom  float64 `json:"zoom,omitempty"`
	PanX  int     `json:"panX,omitempty"`
	PanY  int     `json:"panY,omitempty"`
}

type sessionData struct {
	Tabs       []sessionTab    `json:"tabs"`
	Active     int             `json:"active"`
	Playing    bool            `json:"playing,omitempty"`
	NewCounter int             `json:"newCounter"`
	Particle   json.RawMessage `json:"particle,omitempty"`
}

func (a *App) sessionFile() string {
	if a.settingsPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.settingsPath), "session.json")
}

func (a *App) sessionSnapshot() sessionData {
	s := sessionData{Tabs: []sessionTab{}, Playing: a.playMode, NewCounter: a.newCounter, Particle: a.particleSnapshot()}
	for i, d := range a.docs {
		t := sessionTab{Kind: d.Kind, Title: d.Title}
		switch {
		case d.Level != nil:
			e := d.Level
			t.Title, t.Path, t.Dirty, t.Zoom, t.PanX, t.PanY = e.Name, e.Path, e.Dirty, e.Zoom, e.PanX, e.PanY
			if e.GMap == nil || e.Path == "" {
				t.Data = e.Data()
			}
		case d.Gani != nil:
			t.Path, t.Dirty, t.Data = d.GaniPath, d.GaniDirty, d.Gani.Encode()
		case d.Kind == KindScript:
			continue
		}
		if i == a.active {
			s.Active = len(s.Tabs)
		}
		s.Tabs = append(s.Tabs, t)
	}
	return s
}

// SaveSession records the open tabs so the next launch can reopen them.
func (a *App) SaveSession() {
	path := a.sessionFile()
	if path == "" {
		return
	}
	data, err := json.Marshal(a.sessionSnapshot())
	if err != nil || bytes.Equal(data, a.sessionSaved) {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if os.WriteFile(path, data, 0o644) == nil {
		a.sessionSaved = data
	}
}

func (a *App) finishSessionFrame(now time.Time) {
	if a.resumePlay {
		a.resumePlay = false
		a.togglePlay()
	}
	changed := len(a.docs) != a.sessionTabs || a.active != a.sessionActive || a.playMode != a.sessionPlaying
	if !changed && now.Sub(a.sessionAt) < 5*time.Second {
		return
	}
	a.sessionTabs, a.sessionActive, a.sessionPlaying, a.sessionAt = len(a.docs), a.active, a.playMode, now
	a.SaveSession()
}

func (a *App) restoreSession() {
	path := a.sessionFile()
	if path == "" {
		return
	}
	data, err := os.ReadFile(path)
	var s sessionData
	if err != nil || json.Unmarshal(data, &s) != nil {
		return
	}
	a.restoreParticle(s.Particle)
	previous, previousActive := a.docs, a.active
	a.docs, a.active = nil, -1
	active := -1
	for i, t := range s.Tabs {
		if !a.restoreTab(t) {
			continue
		}
		if i == s.Active {
			active = len(a.docs) - 1
		}
	}
	if len(a.docs) == 0 {
		a.docs, a.active = previous, previousActive
		return
	}
	if a.active = active; active < 0 {
		a.active = len(a.docs) - 1
	} else {
		a.resumePlay = s.Playing && a.docs[active].Level != nil
	}
	a.newCounter = max(a.newCounter, s.NewCounter)
}

func (a *App) restoreTab(t sessionTab) bool {
	switch t.Kind {
	case KindLevel:
		var e *level.Editor
		var err error
		if t.Data == nil {
			e, err = level.Open(t.Path)
		} else {
			name := t.Path
			if name == "" {
				name = t.Title
			}
			e, err = level.LoadData(t.Data, name)
		}
		if err != nil {
			return false
		}
		e.Path, e.Name, e.Dirty, e.Zoom, e.PanX, e.PanY = t.Path, t.Title, t.Dirty && t.Data != nil, t.Zoom, t.PanX, t.PanY
		a.openDocument(&Doc{Kind: KindLevel, Title: t.Title, Level: e})
	case KindGani:
		if a.openGani(strings.TrimPrefix(t.Title, "*"), t.Data, t.Path) != nil {
			return false
		}
		d := a.docs[len(a.docs)-1]
		d.Title, d.GaniDirty = t.Title, t.Dirty
	case KindParticle, KindLevelGen, KindGmapGen, KindSetshape, KindBeautify:
		a.openDocument(&Doc{Kind: t.Kind, Title: t.Title})
	default:
		return false
	}
	return true
}
