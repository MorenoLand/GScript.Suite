package app

import (
	"strconv"
	"strings"
)

var particleImageNames = []string{"aincrad_effect-smoke.gif", "delt_aciddrop.png", "delt_honeydrop.png", "delt_overhead_dragon_particle2.png", "era_kozzy-circle-2.png", "fire.gif", "g4_animation_fire.gif", "g4_particle_bluelight.png", "g4_particle_bluex.png", "g4_particle_bubble.png", "g4_particle_cloud.png", "g4_particle_halo.png", "g4_particle_leaf.png", "g4_particle_minus.png", "g4_particle_ring.png", "g4_particle_sbubble.png", "g4_particle_smoke.png", "g4_particle_spark.png", "g4_particle_spark3.png", "g4_particle_spark3a.png", "g4_particle_sun.png", "g4_particle_tornado.png", "g4_particle_whitespot.png", "g4_particle_x.png", "g4_particle_yellowlight.png", "light2.png", "light2s.png", "light4.png", "ol_whom-effect26-heartup4.gif", "smoke.gif", "smoke.png", "smoke2.png", "smoke3.png", "tig-raindrop.gif"}

// setField writes one visual editor input into the emitter, the selected particle or the selected modifier.
func (p *particleTool) setField(id, text string) {
	cfg := &p.system.Config
	text = strings.TrimSpace(text)
	switch id {
	case "peCustom":
		if text != "" && p.selected >= 0 && p.selected < len(cfg.Particles) {
			cfg.Particles[p.selected].Image = text
		}
		return
	case "peOffset":
		parts := strings.Split(strings.Trim(text, "{} "), ",")
		if len(parts) != 3 {
			return
		}
		var offset [3]float64
		for i, part := range parts {
			v, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
			if err != nil {
				return
			}
			offset[i] = v
		}
		cfg.Offset = offset
		return
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return
	}
	switch id {
	case "peDelayMin":
		cfg.DelayMin = v
	case "peDelayMax":
		cfg.DelayMax = v
	case "peNrof":
		cfg.NrofParticles = int(v)
	case "peMax":
		cfg.MaxParticles = int(v)
	case "peLayer":
		cfg.Layer = int(v)
	}
	if p.modSel >= 0 && p.modSel < len(cfg.Modifiers) {
		m := &cfg.Modifiers[p.modSel]
		if target := map[string]*float64{"peModMinT": &m.MinTime, "peModMaxT": &m.MaxTime, "peModMinV": &m.MinVal, "peModMaxV": &m.MaxVal}[id]; target != nil {
			*target = v
		}
	}
	if p.selected < 0 || p.selected >= len(cfg.Particles) {
		return
	}
	t := &cfg.Particles[p.selected]
	if target := map[string]*float64{"peLifetime": &t.Lifetime, "peSpeed": &t.Speed, "peAngle": &t.Angle, "peZAngle": &t.ZAngle, "peZoom": &t.Zoom, "peAlpha": &t.Alpha, "peMode": &t.Mode, "peRed": &t.Red, "peGreen": &t.Green, "peBlue": &t.Blue, "peStretchX": &t.StretchX, "peStretchY": &t.StretchY, "peRotation": &t.Rotation, "peSpin": &t.Spin}[id]; target != nil {
		*target = v
	} else if id == "pePLayer" {
		t.Layer = int(v)
	}
}
