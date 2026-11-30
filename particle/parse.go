package particle

import (
	"math"
	"math/rand"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const modifierArgs = `\s*\(\s*"([^"]+)"\s*,\s*([^,]+)\s*,\s*([^,]+)\s*,\s*"([^"]+)"\s*,\s*"([^"]+)"\s*,\s*(.+?)\s*,\s*((?:[^),]|\([^)]*\))+)\s*\)`

var (
	emitModifierRe     = regexp.MustCompile(`(?i)(?:emitter\.)?addemitmodifier` + modifierArgs)
	templateModifierRe = regexp.MustCompile(`(?i)(?:emitter\.)?addtemplatemodifier` + modifierArgs)
	localModifierRe    = regexp.MustCompile(`(?i)(?:emitter\.)?addlocalmodifier` + modifierArgs)
	globalModifierRe   = regexp.MustCompile(`(?i)addglobalmodifier` + modifierArgs)
	advanceRe          = regexp.MustCompile(`(?i)^(?:emitter\.)?advancetime\s*\(\s*(.+?)\s*\)\s*;?$`)
	removeModifiersRe  = regexp.MustCompile(`(?i)^(?:emitter\.)?removemodifiers\s*\(\s*\)\s*;?$`)
	removeParticlesRe  = regexp.MustCompile(`(?i)^(?:emitter\.)?removeparticles\s*\(\s*\)\s*;?$`)
	randomStringRe     = regexp.MustCompile(`(?i)randomstring\s*\(\s*\{([^}]*)\}\s*\)`)
	quotedRe           = regexp.MustCompile(`"([^"]+)"`)
	arrayRe            = regexp.MustCompile(`\{\s*([^,]+)\s*,\s*([^,]+)\s*,\s*([^}]+)\s*\}`)
	listRe             = regexp.MustCompile(`\{([^}]*)\}`)
	leadingNumberRe    = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?`)
	showImageRe        = regexp.MustCompile(`(?i)^showimg\s*\(\s*(\d+)\s*,\s*"([^"]+)"\s*,\s*(.+?)\s*,\s*(.+?)\s*\)\s*;?$`)
	hideImageRe        = regexp.MustCompile(`(?i)^hideimg\s*\(\s*(\d+)\s*\)\s*;?$`)
	imageZoomRe        = regexp.MustCompile(`(?i)^changeimgzoom\s*\(\s*(\d+)\s*,\s*(.+?)\s*\)\s*;?$`)
	imageVisRe         = regexp.MustCompile(`(?i)^changeimgvis\s*\(\s*(\d+)\s*,\s*(.+?)\s*\)\s*;?$`)
	imageColorsRe      = regexp.MustCompile(`(?i)^changeimgcolors\s*\(\s*(\d+)\s*,\s*(.+?)\s*,\s*(.+?)\s*,\s*(.+?)\s*,\s*(.+?)\s*\)\s*;?$`)
	xRe                = regexp.MustCompile(`(?i)^x\s*=\s*(.+?);?$`)
	yRe                = regexp.MustCompile(`(?i)^y\s*=\s*(.+?);?$`)
	onlyParticleRe     = regexp.MustCompile(`(?i)^emitter\.particle\.(\w+)\s*=\s*(.+?);?$`)
	onlyEmitterRe      = regexp.MustCompile(`(?i)^emitter\.(\w+)\s*=\s*(.+?);?$`)
	strictLocalRe      = regexp.MustCompile(`(?i)^(?:[\w.]+\s*=\s*)?emitter\.addlocalmodifier` + modifierArgs)
	addModRe           = regexp.MustCompile(`(?i)(?:([\w.]+)\.)?\baddmod\s*\(\s*"([^"]+)"\s*,\s*"([^"]+)"\s*,\s*([^,]+)\s*,\s*((?:[^),]|\([^)]*\))+)\s*\)`)
	modVarRe           = regexp.MustCompile(`(?i)([\w.]+)\s*=\s*(?:emitter\.)?add(?:local|global|emit|template)modifier`)
	withModRe          = regexp.MustCompile(`(?i)^with\s*\(\s*(.*?)\s*\)\s*\{?$`)
	emitRe             = regexp.MustCompile(`(?i)^(?:emitter\.)?emit\s*\(\s*\)\s*;?$`)
	emitAtRe           = regexp.MustCompile(`(?i)^(?:emitter\.)?emitat\s*\(\s*(.+?)\s*\)\s*;?$`)
	advancedRe         = regexp.MustCompile(`(?i)findimg\s*\(|emitter\.particle\.`)
	conditionalRe      = regexp.MustCompile(`(?i)if\s*\(\s*this\.attr\[2\]\s*==\s*"Graal5516715"\s*\)\s*\{([^{}]*)\}\s*else\s*\{([^{}]*)\}`)
	loopRe             = regexp.MustCompile(`(?i)for\s*\(\s*temp\.(\w+)\s*=\s*([^;]+)\s*;\s*temp\.(\w+)\s*<\s*([^;]+)\s*;\s*temp\.(\w+)\+\+\s*\)`)
	loopBodyRe         = regexp.MustCompile(`(?i)for\s*\(\s*temp\.\w+\s*=\s*[^;]+\s*;\s*temp\.\w+\s*<\s*[^;]+\s*;\s*temp\.\w+\+\+\s*\)\s*\{[\s\S]*?\n\s*\}`)
	findImageRe        = regexp.MustCompile(`(?i)with\s*\(\s*findimg\s*\(([^)]*)\)\s*\)`)
	lineCommentRe      = regexp.MustCompile(`(?m)//.*$`)
	blockCommentRe     = regexp.MustCompile(`/\*[\s\S]*?\*/`)
	dropRe             = regexp.MustCompile(`(?i)with\s*\(\s*(dropemitter|dropwateremitter)\s*\)`)
	emitterIndexRe     = regexp.MustCompile(`(?i)with\s*\(\s*emitter\.particles\[(\d+)\]`)
	indexRe            = regexp.MustCompile(`(?i)with\s*\(\s*particles\[(\d+)\]`)
	withParticleRe     = regexp.MustCompile(`(?i)with\s*\(\s*particle\s*\)`)
	withRe             = regexp.MustCompile(`(?i)with\s*\(\s*(findimg|emitter|emitter\.particle)`)
	assignRe           = regexp.MustCompile(`(\w+)\s*=\s*(.+?)(?:;|$)`)
	singleParticleRe   = regexp.MustCompile(`(?i)emitter\.particle\.(\w+)\s*=\s*(.+);?$`)
	emitterAssignRe    = regexp.MustCompile(`(?i)emitter\.(\w+)\s*=\s*(.+?)(?:;|$)`)
	indexedParticleRe  = regexp.MustCompile(`(?i)emitter\.particles?\[?(\d+)?\]?\.(\w+)\s*=\s*(.+);?$`)
	dropParticleRe     = regexp.MustCompile(`particle\.(\w+)\s*=\s*(.+?)(?:;|$)`)
)

type env map[string]float64

func newEnv(loopVar string, loopValue int, time float64) env {
	modifier := time * (math.Pi / 3.2)
	e := env{"pi": math.Pi, "thiso.x": 0, "thiso.y": 0, "this.x": 0, "this.y": 0, "player.x": 0, "player.y": 0, "thiso.modifier": modifier, "lights": 10, "radius": 5 + math.Cos(modifier), "inc": math.Pi * 2 / 10, "x": 0, "y": 0}
	if loopVar != "" {
		e["temp."+strings.ToLower(loopVar)] = float64(loopValue)
	}
	return e
}

type expression struct {
	text string
	pos  int
	env  env
	bad  bool
}

// evaluate computes a GraalScript arithmetic expression.
func evaluate(text string, e env) (float64, bool) {
	p := &expression{text: strings.TrimSuffix(strings.TrimSpace(text), ";"), env: e}
	v := p.sum()
	p.space()
	return v, !p.bad && p.pos == len(p.text) && p.text != "" && !math.IsNaN(v) && !math.IsInf(v, 0)
}

func (p *expression) space() {
	for p.pos < len(p.text) && (p.text[p.pos] == ' ' || p.text[p.pos] == '\t') {
		p.pos++
	}
}

func (p *expression) eat(token string) bool {
	p.space()
	if strings.HasPrefix(p.text[p.pos:], token) {
		p.pos += len(token)
		return true
	}
	return false
}

func (p *expression) sum() float64 {
	v := p.product()
	for {
		switch {
		case p.eat("+"):
			v += p.product()
		case p.eat("-"):
			v -= p.product()
		default:
			return v
		}
	}
}

func (p *expression) product() float64 {
	v := p.power()
	for {
		switch {
		case p.eat("*"):
			v *= p.power()
		case p.eat("/"):
			v /= p.power()
		case p.eat("%"):
			v = math.Mod(v, p.power())
		default:
			return v
		}
	}
}

func (p *expression) power() float64 {
	v := p.unary()
	if p.eat("^") || p.eat("**") {
		return math.Pow(v, p.power())
	}
	return v
}

func (p *expression) unary() float64 {
	switch {
	case p.eat("-"):
		return -p.unary()
	case p.eat("+"):
		return p.unary()
	case p.eat("("):
		v := p.sum()
		p.bad = p.bad || !p.eat(")")
		return v
	}
	if m := leadingNumberRe.FindString(p.text[p.pos:]); m != "" {
		p.pos += len(m)
		v, _ := strconv.ParseFloat(m, 64)
		return v
	}
	start := p.pos
	for p.pos < len(p.text) && (p.text[p.pos] == '_' || p.text[p.pos] == '.' || p.text[p.pos] >= '0' && p.text[p.pos] <= '9' || p.text[p.pos]|32 >= 'a' && p.text[p.pos]|32 <= 'z') {
		p.pos++
	}
	name := strings.TrimPrefix(strings.ToLower(p.text[start:p.pos]), "math.")
	if !p.eat("(") {
		v, ok := p.env[name]
		if !ok && name == "pi" {
			v, ok = math.Pi, true
		}
		p.bad = p.bad || !ok
		return v
	}
	var args []float64
	for !p.eat(")") {
		args = append(args, p.sum())
		if !p.eat(",") {
			p.bad = p.bad || !p.eat(")")
			break
		}
	}
	arg := func(i int) float64 {
		if i < len(args) {
			return args[i]
		}
		p.bad = true
		return 0
	}
	switch name {
	case "cos":
		return math.Cos(arg(0))
	case "sin":
		return math.Sin(arg(0))
	case "max":
		return slices.Max(append(args, arg(0)))
	case "min":
		return slices.Min(append(args, arg(0)))
	case "int":
		return math.Floor(arg(0))
	case "random":
		return random(arg(0), arg(1))
	case "degtorad":
		return arg(0) * math.Pi / 180
	case "getangle":
		return math.Atan2(-arg(1), arg(0))
	}
	p.bad = true
	return 0
}

func randomChoice(text string) (string, bool) {
	m := randomStringRe.FindStringSubmatch(text)
	if m == nil {
		return "", false
	}
	var values []string
	for _, v := range strings.Split(m[1], ",") {
		if v = strings.TrimSpace(v); v != "" {
			values = append(values, v)
		}
	}
	if len(values) == 0 {
		return "", false
	}
	return values[rand.Intn(len(values))], true
}

func numeric(text string) float64 {
	text = strings.TrimSpace(text)
	if v, ok := randomChoice(text); ok {
		return numeric(v)
	}
	if v, ok := evaluate(text, env{"pi": math.Pi}); ok {
		return v
	}
	v, _ := strconv.ParseFloat(leadingNumberRe.FindString(text), 64)
	return v
}

func gs2Value(text string, e env) float64 {
	if v, ok := evaluate(text, e); ok {
		return v
	}
	return numeric(text)
}

func stringValue(text string) string {
	if v, ok := randomChoice(text); ok {
		return stringValue(v)
	}
	if m := quotedRe.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return strings.Trim(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text), ";")), `"'`)
}

func arrayValue(text string) (out [3]float64) {
	if m := arrayRe.FindStringSubmatch(text); m != nil {
		out = [3]float64{numeric(m[1]), numeric(m[2]), numeric(m[3])}
	}
	return out
}

func numberList(text string) (out []float64) {
	if m := listRe.FindStringSubmatch(text); m != nil {
		text = m[1]
	}
	for _, v := range strings.Split(strings.Trim(strings.TrimSpace(text), `"';`), ",") {
		out = append(out, numeric(v))
	}
	return out
}

func boolValue(text string) bool {
	text = strings.TrimRight(strings.TrimSpace(strings.ToLower(text)), ";")
	return text == "true" || text == "1"
}

func newTemplate() Template {
	return Template{Zoom: 1, Alpha: 1, Red: 1, Green: 1, Blue: 1, StretchX: 1, StretchY: 1, Dir: 2}
}

// customShadow replaces the default shadow, one pixel down and right in black, with the template's own.
func (t *Template) customShadow() {
	if !t.CustomShadow {
		t.CustomShadow, t.Shift, t.Tint = true, [2]float64{1, 1}, [4]float64{0, 0, 0, 1}
	}
}

func direction(text string) int {
	if i := slices.Index([]string{"up", "left", "down", "right"}, strings.ToLower(stringValue(text))); i >= 0 {
		return i
	}
	return int(numeric(stringValue(text))) & 3
}

func setParticle(t *Template, prop, value string, number func(string) float64) {
	switch prop {
	case "image":
		t.Image = stringValue(value)
	case "text":
		t.Text = stringValue(value)
	case "sound":
		t.Sound = stringValue(value)
	case "polygon":
		t.Polygon = numberList(value)
	case "ani":
		name, dir, found := strings.Cut(stringValue(value), ",")
		t.Ani = strings.TrimSpace(name)
		if found {
			t.Dir = direction(dir)
		}
	case "dir":
		t.Dir = direction(value)
	case "font":
		t.Font = stringValue(value)
	case "style":
		t.Style = stringValue(value)
	case "textshadow":
		t.Shadow = boolValue(value)
	case "useowncenter":
		t.OwnCenter = boolValue(value)
	case "rotationcenter":
		copy(t.Center[:], numberList(value))
	case "shadowoffset":
		t.customShadow()
		copy(t.Shift[:], numberList(value))
	case "shadowcolor":
		t.customShadow()
		copy(t.Tint[:], numberList(value))
	case "partx", "party", "partw", "parth":
		t.Part[strings.IndexByte("xywh", prop[4])] = max(0, min(16000, int(number(value))))
	case "offset", "attachoffset":
		t.Offset = arrayValue(value)
	case "movementvector":
		v := arrayValue(value)
		for i := range v {
			if !t.HasMove[i] {
				t.Move[i], t.HasMove[i] = v[i], true
			}
		}
	case "movex", "movey", "movez":
		i := int(prop[4] - 'x')
		t.Move[i], t.HasMove[i] = number(value), true
	default:
		fields := map[string]*float64{"zoom": &t.Zoom, "red": &t.Red, "green": &t.Green, "blue": &t.Blue, "alpha": &t.Alpha, "mode": &t.Mode, "lifetime": &t.Lifetime, "angle": &t.Angle, "zangle": &t.ZAngle, "speed": &t.Speed, "rotation": &t.Rotation, "spin": &t.Spin, "stretchx": &t.StretchX, "stretchy": &t.StretchY}
		if f := fields[prop]; f != nil {
			*f = number(value)
			if prop == "stretchx" || prop == "stretchy" {
				*f = limitStretch(*f)
			}
		} else if prop == "layer" {
			t.Layer = int(number(value))
		}
	}
}

func (c *Config) particle(i int) *Template {
	for len(c.Particles) <= min(i, 99) {
		c.Particles = append(c.Particles, newTemplate())
	}
	return &c.Particles[min(i, 99)]
}

func (c *Config) assign(prop, value string) bool {
	flags := map[string]*bool{"emitautomatically": &c.EmitAutomatically, "firstinfront": &c.FirstInFront, "checkbelowterrain": &c.CheckBelowTerrain, "forceaboveterrain": &c.ForceAboveTerrain, "emitatterrainheight": &c.EmitAtTerrainHeight, "autorotation": &c.AutoRotation, "wraptoclippingbox": &c.WrapToClippingBox, "cliptoscreen": &c.ClipToScreen, "noclipping": &c.NoClipping, "isfrozen": &c.Frozen, "attachposition": &c.AttachPosition}
	if f := flags[prop]; f != nil {
		*f = boolValue(value)
		return true
	}
	switch prop {
	case "delaymin":
		c.DelayMin = numeric(value)
	case "delaymax":
		c.DelayMax = numeric(value)
	case "nrofparticles":
		c.NrofParticles = int(math.Floor(numeric(value)))
	case "maxparticles":
		c.MaxParticles = int(math.Floor(numeric(value)))
	case "particletypes":
		c.ParticleTypes = int(math.Floor(numeric(value)))
	case "emissionoffset":
		c.Offset = arrayValue(value)
	case "clippingbox":
		if m := listRe.FindStringSubmatch(value); m != nil {
			value = m[1]
		}
		box := [6]float64{}
		for i, v := range strings.Split(value, ",") {
			if i < 6 {
				box[i] = numeric(v)
			}
		}
		c.ClippingBox = &box
	case "particlelifetime":
		c.ParticleLifetime = numeric(value)
	case "movementfactor":
		v := numeric(value)
		c.MoveScale = &v
	case "layer":
		c.Layer = int(numeric(value))
	case "continueafterdestroy", "showontop", "showonground", "switchyandzaxis":
	default:
		return false
	}
	return true
}

func newModifier(m []string, scope string, in ...env) Modifier {
	e := newEnv("", 0, 0)
	if len(in) > 0 {
		e = in[0]
	}
	last := m[7]
	if strings.Contains(last, "(") && !strings.HasSuffix(last, ")") {
		last += ")"
	}
	return Modifier{Scope: scope, Type: strings.ToLower(m[1]), MinTime: gs2Value(m[2], e), MaxTime: gs2Value(m[3], e), Attribute: strings.ToLower(m[4]), Operation: strings.ToLower(m[5]), MinVal: gs2Value(m[6], e), MaxVal: gs2Value(last, e)}
}

// modRef is where a parsed modifier sits, so addmod can extend it.
type modRef struct {
	template bool
	index    int
}

func (c *Config) addModifier(line string, m Modifier, template bool) {
	list := &c.Modifiers
	if template {
		list = &c.TemplateModifiers
	}
	*list = append(*list, m)
	c.recent = &modRef{template, len(*list) - 1}
	if v := modVarRe.FindStringSubmatch(line); v != nil {
		if c.vars == nil {
			c.vars = map[string]modRef{}
		}
		c.vars[strings.ToLower(v[1])] = *c.recent
	}
}

func (c *Config) addMod(m []string) {
	ref := c.recent
	if r, ok := c.vars[strings.ToLower(m[1])]; ok {
		ref = &r
	}
	if ref == nil {
		return
	}
	list := c.Modifiers
	if ref.template {
		list = c.TemplateModifiers
	}
	if ref.index < len(list) {
		e := newEnv("", 0, 0)
		list[ref.index].Extra = append(list[ref.index].Extra, Change{strings.ToLower(m[2]), strings.ToLower(m[3]), gs2Value(m[4], e), gs2Value(m[5], e)})
	}
}

func (c *Config) statement(line string) bool {
	if m := addModRe.FindStringSubmatch(line); m != nil {
		c.addMod(m)
		return true
	}
	if m := emitModifierRe.FindStringSubmatch(line); m != nil {
		c.addModifier(line, newModifier(m, "local"), true)
		return true
	}
	if m := withModRe.FindStringSubmatch(line); m != nil {
		if r, ok := c.vars[strings.ToLower(m[1])]; ok {
			c.recent = &r
			return true
		}
	}
	if emitRe.MatchString(line) {
		c.Emits = append(c.Emits, Burst{})
		return true
	}
	if m := emitAtRe.FindStringSubmatch(line); m != nil {
		text, e, at := m[1], newEnv("", 0, 0), [3]float64{}
		if list := listRe.FindStringSubmatch(text); list != nil {
			text = list[1]
		}
		for i, v := range strings.Split(strings.Trim(text, `"'`), ",") {
			if i < 3 {
				at[i] = gs2Value(v, e)
			}
		}
		c.Emits = append(c.Emits, Burst{At: &at})
		return true
	}
	if m := advanceRe.FindStringSubmatch(line); m != nil {
		c.AdvanceTime += max(0, numeric(m[1]))
		return true
	}
	if removeModifiersRe.MatchString(line) {
		c.Modifiers, c.TemplateModifiers, c.vars, c.recent = nil, nil, nil, nil
		return true
	}
	return removeParticlesRe.MatchString(line)
}

func newConfig() Config {
	return Config{Name: "Custom", DelayMin: 1, DelayMax: 1, MaxParticles: 100000, ParticleTypes: 1, EmitAutomatically: true, FirstInFront: true, ParticleLifetime: 1}
}

func stripComment(line string) string {
	if i := strings.Index(line, "//"); i >= 0 {
		line = line[:i]
	}
	return strings.TrimSpace(line)
}

func staticImages(code string) []StaticImage {
	images := map[int]*StaticImage{}
	hidden := map[int]bool{}
	e := newEnv("", 0, 0)
	find := func(re *regexp.Regexp, line string) ([]string, *StaticImage) {
		m := re.FindStringSubmatch(line)
		if m == nil {
			return nil, nil
		}
		id, _ := strconv.Atoi(m[1])
		return m, images[id]
	}
	for _, raw := range strings.Split(code, "\n") {
		line := stripComment(raw)
		if m := showImageRe.FindStringSubmatch(line); m != nil {
			id, _ := strconv.Atoi(m[1])
			images[id], hidden[id] = &StaticImage{ID: id, Image: m[2], X: gs2Value(m[3], e), Y: gs2Value(m[4], e), Zoom: 1, Red: 1, Green: 1, Blue: 1, Alpha: 1}, false
		} else if m, item := find(hideImageRe, line); m != nil {
			if item != nil {
				hidden[item.ID] = true
			}
		} else if m, item := find(imageZoomRe, line); item != nil {
			item.Zoom = gs2Value(m[2], e)
		} else if m, item := find(imageVisRe, line); item != nil {
			item.Layer = int(gs2Value(m[2], e))
		} else if m, item := find(imageColorsRe, line); item != nil {
			item.Red, item.Green, item.Blue, item.Alpha = gs2Value(m[2], e), gs2Value(m[3], e), gs2Value(m[4], e), gs2Value(m[5], e)
		}
	}
	var out []StaticImage
	for id, item := range images {
		if !hidden[id] {
			out = append(out, *item)
		}
	}
	slices.SortFunc(out, func(a, b StaticImage) int {
		if a.Layer != b.Layer {
			return a.Layer - b.Layer
		}
		return a.ID - b.ID
	})
	return out
}

type block struct {
	match []string
	body  string
}

func blockEnd(code string, open int) int {
	depth, quote := 0, byte(0)
	for i := open; i < len(code); i++ {
		switch c := code[i]; {
		case quote != 0:
			if c == quote && code[i-1] != '\\' {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '{':
			depth++
		case c == '}':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

func blocks(code string, re *regexp.Regexp) (out []block) {
	for at := 0; at < len(code); {
		loc := re.FindStringSubmatchIndex(code[at:])
		if loc == nil {
			break
		}
		start, next := at+loc[0], at+loc[1]
		open := strings.IndexByte(code[start:], '{')
		if open < 0 {
			break
		}
		open += start
		end := blockEnd(code, open)
		if end < 0 {
			at = next
			continue
		}
		match := make([]string, len(loc)/2)
		for i := range match {
			if loc[i*2] >= 0 {
				match[i] = code[at+loc[i*2] : at+loc[i*2+1]]
			}
		}
		out = append(out, block{match, code[open+1 : end]})
		at = end + 1
	}
	return out
}

func advancedEmitter(body, loopVar string, loopValue int) *Config {
	c := newConfig()
	c.Particles = []Template{newTemplate()}
	e := newEnv(loopVar, loopValue, 0)
	var xExpr, yExpr, angleExpr string
	for _, raw := range strings.Split(body, "\n") {
		line := stripComment(raw)
		if line == "" {
			continue
		}
		if m := xRe.FindStringSubmatch(line); m != nil {
			xExpr = m[1]
			v := gs2Value(xExpr, e)
			c.X, e["x"] = &v, v
		} else if m := yRe.FindStringSubmatch(line); m != nil {
			yExpr = m[1]
			v := gs2Value(yExpr, e)
			c.Y, e["y"] = &v, v
		} else if m := onlyParticleRe.FindStringSubmatch(line); m != nil {
			prop, value := strings.ToLower(m[1]), strings.TrimSpace(m[2])
			if prop == "angle" {
				angleExpr = value
			}
			setParticle(&c.Particles[0], prop, value, func(s string) float64 { return gs2Value(s, e) })
		} else if m := onlyEmitterRe.FindStringSubmatch(line); m != nil && c.assign(strings.ToLower(m[1]), strings.TrimSpace(m[2])) {
		} else if c.statement(line) {
		} else if m := strictLocalRe.FindStringSubmatch(line); m != nil {
			c.addModifier(line, newModifier(m, "local", e), false)
		}
	}
	if t := c.Particles[0]; t.Image == "" && t.Ani == "" && t.Text == "" {
		return nil
	}
	if loopVar != "" && (xExpr != "" || yExpr != "" || angleExpr != "") {
		c.Orbit = &Orbit{loopVar, loopValue, xExpr, yExpr, angleExpr}
	}
	return &c
}

func parseAdvanced(code string) *Config {
	if !advancedRe.MatchString(code) {
		return nil
	}
	for previous := ""; previous != code; {
		previous, code = code, conditionalRe.ReplaceAllString(code, "$1")
	}
	var emitters []Config
	add := func(c *Config) {
		if c != nil {
			emitters = append(emitters, *c)
		}
	}
	for _, loop := range blocks(code, loopRe) {
		name := loop.match[1]
		if !strings.EqualFold(name, loop.match[3]) || !strings.EqualFold(name, loop.match[5]) {
			continue
		}
		e := newEnv("", 0, 0)
		start, end := int(math.Floor(gs2Value(loop.match[2], e))), int(math.Floor(gs2Value(loop.match[4], e)))
		withs := blocks(loop.body, findImageRe)
		for i := start; i < min(end, start+200); i++ {
			for _, w := range withs {
				add(advancedEmitter(w.body, name, i))
			}
		}
	}
	for _, w := range blocks(loopBodyRe.ReplaceAllString(code, ""), findImageRe) {
		add(advancedEmitter(w.body, "", 0))
	}
	if len(emitters) == 0 {
		return nil
	}
	c := newConfig()
	c.Particles, c.Modifiers, c.Emitters = slices.Clone(emitters[0].Particles), slices.Clone(emitters[0].Modifiers), emitters
	return &c
}

// Parse reads a GS2 particle script into an emitter configuration.
func Parse(code string) Config {
	original := code
	code = blockCommentRe.ReplaceAllString(lineCommentRe.ReplaceAllString(strings.ReplaceAll(code, "\r", ""), ""), "")
	statics := staticImages(code)
	if advanced := parseAdvanced(code); advanced != nil {
		advanced.Statics, advanced.Script = statics, original
		return *advanced
	}
	config := newConfig()
	config.Statics = statics
	var context, dropContext []string
	var drop *Config
	inEmitter, inDrop, current := false, false, 0
	top := func() string {
		if len(context) == 0 {
			return ""
		}
		return context[len(context)-1]
	}
	set := func(c *Config, index int, prop, value string) {
		setParticle(c.particle(index), strings.ToLower(prop), strings.TrimSpace(value), numeric)
	}
	for _, raw := range strings.Split(code, "\n") {
		line := stripComment(raw)
		if line == "" {
			continue
		}
		target := &config
		if inDrop {
			target = drop
		}
		if m := withModRe.FindStringSubmatch(line); m != nil {
			if _, known := target.vars[strings.ToLower(m[1])]; known || strings.Contains(strings.ToLower(m[1]), "modifier(") {
				if !target.statement(line) {
					target.modifier(line)
				}
				if inDrop {
					dropContext = append(dropContext, "modifier")
				} else {
					context = append(context, "modifier")
				}
				continue
			}
		}
		if addModRe.MatchString(line) {
			target.statement(line)
			continue
		}
		if m := dropRe.FindStringSubmatch(line); m != nil {
			inDrop, dropContext = true, nil
			context = append(context, strings.ToLower(m[1]))
			d := newConfig()
			d.EmitAutomatically, drop = false, &d
			continue
		}
		m := emitterIndexRe.FindStringSubmatch(line)
		if m == nil {
			m = indexRe.FindStringSubmatch(line)
		}
		if m != nil {
			current, _ = strconv.Atoi(m[1])
			context = append(context, "particle")
			continue
		}
		if withParticleRe.MatchString(line) && !inDrop {
			context, current = append(context, "particle"), 0
			continue
		}
		if m := withRe.FindStringSubmatch(line); m != nil {
			kind := strings.ToLower(m[1])
			if kind != "emitter" {
				kind = "findimg"
			}
			context, inEmitter = append(context, kind), true
			continue
		}
		if line == "}" {
			if inDrop && len(dropContext) > 0 {
				dropContext = dropContext[:len(dropContext)-1]
				continue
			}
			if len(context) > 0 {
				popped := top()
				context = context[:len(context)-1]
				switch popped {
				case "emitter":
					inEmitter = false
				case "particle":
					current = 0
				case "findimg":
					inEmitter = inEmitter && len(context) > 0
				case "dropemitter", "dropwateremitter":
					inDrop = false
					if popped == "dropemitter" {
						config.Drop = drop
					} else {
						config.DropWater = drop
					}
					drop, dropContext = nil, nil
				}
			}
			continue
		}
		if t := top(); t == "emitter" || t == "findimg" {
			if m := assignRe.FindStringSubmatch(line); m != nil && config.assign(strings.ToLower(m[1]), strings.TrimSpace(m[2])) {
				continue
			}
		}
		if !inEmitter && !strings.Contains(line, "emitter.") {
			continue
		}
		if m := singleParticleRe.FindStringSubmatch(line); m != nil {
			set(&config, 0, m[1], m[2])
			continue
		}
		if m := emitterAssignRe.FindStringSubmatch(line); m != nil && config.assign(strings.ToLower(m[1]), strings.TrimSpace(m[2])) {
			continue
		}
		if m := indexedParticleRe.FindStringSubmatch(line); m != nil {
			index := current
			if m[1] != "" {
				index, _ = strconv.Atoi(m[1])
			}
			set(&config, index, m[2], m[3])
			continue
		}
		if top() == "particle" {
			if m := assignRe.FindStringSubmatch(line); m != nil {
				set(&config, current, m[1], m[2])
				continue
			}
		}
		if inDrop {
			if withParticleRe.MatchString(line) {
				dropContext = append(dropContext, "particle")
			} else if m := assignRe.FindStringSubmatch(line); m != nil && len(dropContext) > 0 {
				set(drop, 0, m[1], m[2])
			} else if drop.statement(line) || drop.modifier(line) {
			} else if m != nil && drop.assign(strings.ToLower(m[1]), strings.TrimSpace(m[2])) {
			} else if m := dropParticleRe.FindStringSubmatch(line); m != nil {
				set(drop, 0, m[1], m[2])
			}
			continue
		}
		if !config.statement(line) {
			config.modifier(line)
		}
	}
	if len(config.Particles) == 0 {
		t := newTemplate()
		t.Lifetime, t.Speed = 1, 1
		config.Particles = []Template{t}
	}
	return config
}

func (c *Config) modifier(line string) bool {
	if m := templateModifierRe.FindStringSubmatch(line); m != nil {
		c.addModifier(line, newModifier(m, "local"), true)
	} else if m := localModifierRe.FindStringSubmatch(line); m != nil {
		c.addModifier(line, newModifier(m, "local"), false)
	} else if m := globalModifierRe.FindStringSubmatch(line); m != nil {
		c.addModifier(line, newModifier(m, "global"), false)
	} else {
		return false
	}
	return true
}
