package app

import (
	"encoding/json"
	"image/color"

	"github.com/MorenoLand/GScript.Suite2/particle"
)

type particleSession struct {
	Config    particle.Config `json:"config"`
	Code      *string         `json:"code,omitempty"`
	ShowCode  bool            `json:"showCode"`
	NodeGraph bool            `json:"nodeGraph"`
	Preset    int             `json:"preset"`
	Selected  int             `json:"selected"`
	ModSel    int             `json:"modSelected"`
	Zoom      float64         `json:"zoom"`
	PanX      float64         `json:"panX"`
	PanY      float64         `json:"panY"`
	Bg        color.NRGBA     `json:"bg"`
	Graph     *particleGraph  `json:"graph,omitempty"`
}

func (a *App) particleSnapshot() json.RawMessage {
	p := &a.tool.particle
	if p.system == nil {
		return nil
	}
	s := particleSession{Config: p.system.Config, ShowCode: p.showCode, NodeGraph: p.nodeGraph, Preset: p.preset, Selected: p.selected, ModSel: p.modSel, Zoom: p.zoom, PanX: p.panX, PanY: p.panY, Bg: p.bg, Graph: p.graph}
	if p.code != nil {
		code := p.code.Text()
		s.Code = &code
	}
	data, err := json.Marshal(s)
	if err != nil {
		return nil
	}
	return data
}

func (a *App) restoreParticle(data json.RawMessage) {
	var s particleSession
	if len(data) == 0 || json.Unmarshal(data, &s) != nil {
		return
	}
	p := &a.tool.particle
	p.system, p.showCode, p.nodeGraph, p.preset, p.selected, p.modSel = particle.New(s.Config), s.ShowCode, s.NodeGraph, s.Preset, s.Selected, s.ModSel
	p.zoom, p.panX, p.panY, p.bg = s.Zoom, s.PanX, s.PanY, s.Bg
	if g := s.Graph; g != nil && g.Positions != nil && g.Links != nil && g.Values != nil && g.Zoom > 0 {
		g.selected = map[string]bool{}
		p.graph = g
	}
	if s.Code != nil {
		p.setCode(*s.Code)
	}
}
