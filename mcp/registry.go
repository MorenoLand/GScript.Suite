package mcp

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed catalog.json
var catalogData []byte

type catalogTool struct {
	Name        string          `json:"name"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
	Annotations json.RawMessage `json:"annotations"`
}

type catalogResource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	MimeType    string `json:"mimeType"`
	Text        string `json:"text,omitempty"`
}

type catalog struct {
	Instructions string            `json:"instructions"`
	Tools        []catalogTool     `json:"tools"`
	Resources    []catalogResource `json:"resources"`
	Timeouts     map[string]int    `json:"timeouts"`
}

// Part is one piece of a tool result: text or an image.
type Part struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

// Result is a complete MCP tool result.
type Result struct {
	IsError bool   `json:"isError,omitempty"`
	Content []Part `json:"content"`
}

// ToolError is an expected failure whose message is meant for the calling agent.
type ToolError string

func (e ToolError) Error() string { return string(e) }

// Failf returns a ToolError.
func Failf(format string, args ...any) error { return ToolError(fmt.Sprintf(format, args...)) }

// Handler runs one tool and returns a string, a JSON value, a *Result or a json.RawMessage tool result.
type Handler func(Args) (any, error)

// Activity is one finished tool call.
type Activity struct {
	Tool  string
	Time  time.Time
	OK    bool
	Ms    int64
	Error string
}

// Registry holds the tool handlers and answers the requests the server relays to the application.
type Registry struct {
	// Guard runs a handler while the application state is held. Optional.
	Guard func(func())
	// Changed is called when the activity or server status changed. Optional.
	Changed func()

	catalog  catalog
	handlers map[string]Handler
	unlocked map[string]bool

	mu        sync.Mutex
	activity  []Activity
	busy      int
	queue     chan requestEvent
	cancelled map[string]bool
}

const registryClient = "gsuite-app"
const activityLimit = 200

// NewRegistry loads the tool catalog.
func NewRegistry() *Registry {
	r := &Registry{handlers: map[string]Handler{}, unlocked: map[string]bool{}, cancelled: map[string]bool{}, queue: make(chan requestEvent, 256)}
	if err := json.Unmarshal(catalogData, &r.catalog); err != nil {
		panic(err)
	}
	r.Unlocked("app_get_guide", func(a Args) (any, error) {
		if text, ok := r.resourceText("gsuite://guide/" + a.Str("topic")); ok {
			return text, nil
		}
		return nil, Failf("No guide %q.", a.Str("topic"))
	})
	return r
}

// Tool registers the handler of a catalog tool.
func (r *Registry) Tool(name string, h Handler) { r.handlers[name] = h }

// Unlocked registers a handler that runs without the application state held.
func (r *Registry) Unlocked(name string, h Handler) { r.handlers[name], r.unlocked[name] = h, true }

// Missing lists the catalog tools that have no handler.
func (r *Registry) Missing() []string {
	var out []string
	for _, t := range r.catalog.Tools {
		if r.handlers[t.Name] == nil {
			out = append(out, t.Name)
		}
	}
	return out
}

// Recent returns the latest finished calls, newest first, and the number running.
func (r *Registry) Recent(limit int) ([]Activity, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Activity
	for i := len(r.activity) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, r.activity[i])
	}
	return out, r.busy
}

// Emit receives the server's events; pass it as Options.Emit.
func (r *Registry) Emit(event string, data any) {
	switch value := data.(type) {
	case requestEvent:
		select {
		case r.queue <- value:
		default:
		}
		return
	case cancelEvent:
		r.mu.Lock()
		if len(r.cancelled) > 500 {
			clear(r.cancelled)
		}
		r.cancelled[value.ID] = true
		r.mu.Unlock()
	}
	if event == RemoteActivityEvent {
		if raw, err := json.Marshal(data); err == nil {
			var entry struct {
				Tool, Error string
				Time, Ms    int64
				OK, Running bool
			}
			if json.Unmarshal(raw, &entry) == nil {
				if entry.Running {
					r.begin()
				} else {
					r.record(Activity{Tool: entry.Tool, Time: time.UnixMilli(entry.Time), OK: entry.OK, Ms: entry.Ms, Error: entry.Error})
				}
			}
		}
	}
	r.changed()
}

// Serve registers the manifest with the server and answers its requests one at a time.
func (r *Registry) Serve(s *Server) error {
	manifest, err := r.manifest()
	if err != nil {
		return err
	}
	if err := s.RegisterFrontend(registryClient, manifest); err != nil {
		return err
	}
	go func() {
		for request := range r.queue {
			r.mu.Lock()
			dropped := r.cancelled[request.ID]
			delete(r.cancelled, request.ID)
			r.mu.Unlock()
			if dropped || request.Deadline > 0 && time.Now().UnixMilli() > request.Deadline {
				continue
			}
			answer, err := json.Marshal(r.Handle(request.Method, []byte(request.Params)))
			if err != nil {
				answer, _ = json.Marshal(map[string]any{"error": rpcError{Code: codeInternalError, Message: err.Error()}})
			}
			_ = s.Resolve(request.ID, string(answer))
		}
	}()
	return nil
}

func (r *Registry) manifest() (string, error) {
	tools := []catalogTool{}
	for _, t := range r.catalog.Tools {
		if r.handlers[t.Name] != nil {
			tools = append(tools, t)
		}
	}
	resources := slices.Clone(r.catalog.Resources)
	for i := range resources {
		resources[i].Text = ""
	}
	argument := func(name, description string, required bool) map[string]any {
		return map[string]any{"name": name, "description": description, "required": required}
	}
	data, err := json.Marshal(map[string]any{"instructions": r.catalog.Instructions, "tools": tools, "resources": resources, "resourceTemplates": []any{}, "timeouts": r.catalog.Timeouts, "prompts": []any{
		map[string]any{"name": "build_world", "title": "Build a game world", "description": "Plan and build a complete world in GSuite from a description.", "arguments": []any{argument("description", "What the world should be like: setting, size, places, characters", true), argument("folder", "Absolute path of the folder to create it in", false)}},
		map[string]any{"name": "create_npc", "title": "Write an NPC", "description": "Write a scripted NPC and place it in a level.", "arguments": []any{argument("behaviour", "What the NPC should look like and do", true), argument("level", "Level to place it in; defaults to the active level", false)}},
		map[string]any{"name": "create_animation", "title": "Create an animation", "description": "Create a .gani animation and check it visually.", "arguments": []any{argument("description", "What the animation should show", true)}},
	}})
	return string(data), err
}

func (r *Registry) resourceText(uri string) (string, bool) {
	for _, res := range r.catalog.Resources {
		if res.URI == uri {
			return res.Text, true
		}
	}
	return "", false
}

func promptText(name string, args map[string]string) (string, bool) {
	or := func(value, other string) string {
		if value != "" {
			return value
		}
		return other
	}
	switch name {
	case "build_world":
		folder := "Ask me which folder to create it in, or propose one under the documents folder from app_get_state."
		if args["folder"] != "" {
			folder = "Create it in: " + args["folder"]
		}
		return "Build a game world in GSuite using its MCP tools.\n\nThe world: " + or(args["description"], "(ask me what it should be like)") + "\n" + folder + "\n\nWork like this:\n1. Call app_get_state, then read app_get_guide \"rules\" and \"world-building\".\n2. Tell me your plan in a few lines: the size of the map, its regions, the places and characters in it.\n3. Create the folder, set it as the workspace, and generate the land with world_generate.\n4. Add buildings and scenery with tile objects, interiors as separate levels joined by links, then NPCs with scripts, signs, chests and baddies.\n5. After each stage take a level_screenshot and check it against the plan; fix what looks wrong.\n6. Run level_check on the gmap and every separate level and fix what it reports. Walk the important paths in play mode (play_start, play_move) to check they are passable and the links work.\n7. Save everything (level_save for the gmap and each separate level), then summarise what you built and where the files are.", true
	case "create_npc":
		where := " in the active level"
		if args["level"] != "" {
			where = " in the level " + args["level"]
		}
		return "Create an NPC in GSuite" + where + ".\n\nWhat it should do: " + or(args["behaviour"], "(ask me)") + "\n\nRead app_get_guide \"gscript\", then confirm what the behaviour needs with script_reference and search the user's script folders with script_examples_search. Write the script in GS2, run script_check on it, then place it with level_add_npc at a sensible spot (take a level_screenshot first to choose one). Show me the script and a screenshot of where it stands.", true
	case "create_animation":
		return "Create a .gani animation in GSuite: " + or(args["description"], "(ask me what it should show)") + "\n\nRead app_get_guide \"gani-format\". Open a bundled animation that is close to what is wanted (gani_open with no arguments lists them) and study it with gani_get_text and gani_render_sheet. Then build the new animation with gani_new, gani_set_sprites and gani_set_frames, render it with gani_render_sheet, and adjust offsets and timing until every direction reads well. Show me the final sheet and ask where to save it.", true
	}
	return "", false
}

// Handle answers one relayed MCP request.
func (r *Registry) Handle(method string, params []byte) map[string]any {
	var p struct {
		Name      string          `json:"name"`
		URI       string          `json:"uri"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil && len(params) > 0 {
		return map[string]any{"error": rpcError{Code: codeInvalidParams, Message: err.Error()}}
	}
	switch method {
	case "tools/call":
		return map[string]any{"result": r.Call(p.Name, p.Arguments)}
	case "resources/read":
		if text, ok := r.resourceText(p.URI); ok {
			return map[string]any{"result": map[string]any{"contents": []any{map[string]any{"uri": p.URI, "mimeType": "text/markdown", "text": text}}}}
		}
		return map[string]any{"error": rpcError{Code: -32002, Message: "Resource not found: " + p.URI}}
	case "prompts/get":
		args := map[string]string{}
		_ = json.Unmarshal(p.Arguments, &args)
		if text, ok := promptText(p.Name, args); ok {
			return map[string]any{"result": map[string]any{"messages": []any{map[string]any{"role": "user", "content": Part{Type: "text", Text: text}}}}}
		}
		return map[string]any{"error": rpcError{Code: codeInvalidParams, Message: "Unknown prompt: " + p.Name}}
	}
	return map[string]any{"error": rpcError{Code: codeMethodNotFound, Message: "Method not found: " + method}}
}

func (r *Registry) begin() {
	r.mu.Lock()
	r.busy++
	r.mu.Unlock()
}

func (r *Registry) record(a Activity) {
	r.mu.Lock()
	r.busy = max(0, r.busy-1)
	if r.activity = append(r.activity, a); len(r.activity) > activityLimit {
		r.activity = r.activity[1:]
	}
	r.mu.Unlock()
}

func (r *Registry) changed() {
	if r.Changed != nil {
		r.Changed()
	}
}

// Call runs a tool by name and always returns an MCP tool result.
func (r *Registry) Call(name string, arguments json.RawMessage) any {
	fail := func(message string) *Result {
		return &Result{IsError: true, Content: []Part{{Type: "text", Text: message}}}
	}
	h := r.handlers[name]
	i := slices.IndexFunc(r.catalog.Tools, func(t catalogTool) bool { return t.Name == name })
	if h == nil || i < 0 {
		return fail("Unknown tool: " + name)
	}
	started := time.Now()
	r.begin()
	r.changed()
	var out any
	run := func() {
		defer func() {
			if p := recover(); p != nil {
				out = fail(fmt.Sprintf("Internal error in GSuite: %v", p))
			}
		}()
		var input any = map[string]any{}
		if len(arguments) > 0 && string(arguments) != "null" {
			if err := json.Unmarshal(arguments, &input); err != nil {
				out = fail(err.Error())
				return
			}
		}
		if _, ok := input.(map[string]any); !ok {
			out = fail("The tool arguments must be an object, got " + typeName(input))
			return
		}
		var schema map[string]any
		if err := json.Unmarshal(r.catalog.Tools[i].InputSchema, &schema); err != nil {
			out = fail("Internal error in GSuite: " + err.Error())
			return
		}
		checked, err := validate(schema, input, "")
		if err != nil {
			out = fail(err.Error())
			return
		}
		value, err := h(Args(checked.(map[string]any)))
		var te ToolError
		switch {
		case errors.As(err, &te):
			out = fail(string(te))
		case err != nil:
			out = fail("Internal error in GSuite: " + err.Error())
		default:
			out = toResult(value)
		}
	}
	if r.Guard != nil && !r.unlocked[name] {
		r.Guard(run)
	} else {
		run()
	}
	entry := Activity{Tool: name, Time: started, OK: true, Ms: time.Since(started).Milliseconds()}
	if result, ok := out.(*Result); ok && result.IsError {
		entry.OK = false
		for _, part := range result.Content {
			entry.Error += part.Text
		}
	}
	r.record(entry)
	r.changed()
	return out
}

func toResult(value any) any {
	text := func(s string) *Result { return &Result{Content: []Part{{Type: "text", Text: s}}} }
	switch v := value.(type) {
	case *Result:
		return v
	case json.RawMessage:
		return v
	case nil:
		return text("OK")
	case string:
		return text(v)
	}
	data, err := marshalPlain(value)
	if err != nil {
		return &Result{IsError: true, Content: []Part{{Type: "text", Text: "Internal error in GSuite: " + err.Error()}}}
	}
	return text(data)
}

func marshalPlain(value any) (string, error) {
	var b strings.Builder
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	err := e.Encode(value)
	return strings.TrimSuffix(b.String(), "\n"), err
}

// Parts builds a result from strings, JSON values and image parts.
func Parts(values ...any) *Result {
	out := &Result{}
	for _, value := range values {
		switch v := value.(type) {
		case nil:
		case Part:
			out.Content = append(out.Content, v)
		case string:
			out.Content = append(out.Content, Part{Type: "text", Text: v})
		default:
			data, err := marshalPlain(v)
			if err != nil {
				data = err.Error()
			}
			out.Content = append(out.Content, Part{Type: "text", Text: data})
		}
	}
	return out
}

func typeName(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	case string:
		return "string"
	case bool:
		return "boolean"
	case float64:
		if v == math.Trunc(v) {
			return "integer"
		}
	}
	return "number"
}

func validate(schema map[string]any, value any, path string) (any, error) {
	var types []string
	switch t := schema["type"].(type) {
	case string:
		types = []string{t}
	case []any:
		for _, v := range t {
			if s, ok := v.(string); ok {
				types = append(types, s)
			}
		}
	}
	var failure error
	for _, t := range types {
		converted, err := validateAs(t, schema, value, path)
		if err == nil {
			return converted, nil
		}
		if failure == nil {
			failure = err
		}
	}
	return value, failure
}

func validateAs(kind string, schema map[string]any, value any, path string) (any, error) {
	switch kind {
	case "integer", "number":
		article := map[string]string{"integer": "an integer", "number": "a number"}[kind]
		if s, ok := value.(string); ok {
			if n, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil && !math.IsInf(n, 0) && !math.IsNaN(n) {
				value = n
			}
		}
		n, ok := value.(float64)
		if !ok {
			return value, Failf("%s must be %s, got %s", path, article, typeName(value))
		}
		if kind == "integer" && n != math.Trunc(n) {
			return value, Failf("%s must be a whole number, got %v", path, n)
		}
		if low, ok := schema["minimum"].(float64); ok && n < low {
			return value, Failf("%s must be at least %v, got %v", path, low, n)
		}
		if high, ok := schema["maximum"].(float64); ok && n > high {
			return value, Failf("%s must be at most %v, got %v", path, high, n)
		}
	case "boolean":
		if value == "true" {
			value = true
		}
		if value == "false" {
			value = false
		}
		if _, ok := value.(bool); !ok {
			return value, Failf("%s must be true or false, got %s", path, typeName(value))
		}
	case "string":
		switch v := value.(type) {
		case string:
		case float64:
			value = strconv.FormatFloat(v, 'f', -1, 64)
		case bool:
			value = strconv.FormatBool(v)
		default:
			return value, Failf("%s must be a string, got %s", path, typeName(value))
		}
	case "array":
		list, ok := value.([]any)
		if !ok {
			return value, Failf("%s must be an array, got %s", path, typeName(value))
		}
		if items, ok := schema["items"].(map[string]any); ok {
			list = slices.Clone(list)
			for i := range list {
				item, err := validate(items, list[i], fmt.Sprintf("%s[%d]", path, i))
				if err != nil {
					return value, err
				}
				list[i] = item
			}
			value = list
		}
	case "object":
		if _, ok := value.(map[string]any); !ok {
			return value, Failf("%s must be an object, got %s", path, typeName(value))
		}
		if _, ok := schema["properties"].(map[string]any); ok {
			return validateObject(schema, value.(map[string]any), path)
		}
	case "null":
		if value != nil {
			return value, Failf("%s must be null", path)
		}
	}
	if allowed, ok := schema["enum"].([]any); ok && !slices.Contains(allowed, value) {
		names := make([]string, len(allowed))
		for i, v := range allowed {
			names[i], _ = marshalPlain(v)
		}
		got, _ := marshalPlain(value)
		return value, Failf("%s must be one of %s; got %s", path, strings.Join(names, ", "), got)
	}
	return value, nil
}

func validateObject(schema map[string]any, value map[string]any, path string) (any, error) {
	result := map[string]any{}
	prefix := ""
	if path != "" {
		prefix = path + "."
	}
	properties, _ := schema["properties"].(map[string]any)
	keys := make([]string, 0, len(value))
	for key := range value {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		if value[key] == nil {
			continue
		}
		property, ok := properties[key].(map[string]any)
		if !ok {
			if schema["additionalProperties"] == false {
				valid := make([]string, 0, len(properties))
				for name := range properties {
					valid = append(valid, name)
				}
				slices.Sort(valid)
				if len(valid) == 0 {
					valid = []string{"(none)"}
				}
				return value, Failf("Unknown argument \"%s%s\". Valid arguments: %s", prefix, key, strings.Join(valid, ", "))
			}
			result[key] = value[key]
			continue
		}
		converted, err := validate(property, value[key], prefix+key)
		if err != nil {
			return value, err
		}
		result[key] = converted
	}
	required, _ := schema["required"].([]any)
	for _, name := range required {
		key, _ := name.(string)
		if _, ok := result[key]; !ok {
			note := ""
			if property, ok := properties[key].(map[string]any); ok {
				if d, ok := property["description"].(string); ok && d != "" {
					note = " (" + d + ")"
				}
			}
			return value, Failf("Missing required argument \"%s%s\"%s", prefix, key, note)
		}
	}
	for key, raw := range properties {
		if property, ok := raw.(map[string]any); ok {
			if d, has := property["default"]; has {
				if _, set := result[key]; !set {
					result[key] = d
				}
			}
		}
	}
	return result, nil
}

// Args holds validated tool arguments.
type Args map[string]any

// Has reports whether the argument was given.
func (a Args) Has(key string) bool { _, ok := a[key]; return ok }

// Str returns a string argument or "".
func (a Args) Str(key string) string { s, _ := a[key].(string); return s }

// Num returns a number argument or 0.
func (a Args) Num(key string) float64 { n, _ := a[key].(float64); return n }

// Int returns a number argument truncated, or 0.
func (a Args) Int(key string) int { return int(a.Num(key)) }

// IntOr returns the argument, or other when it was not given.
func (a Args) IntOr(key string, other int) int {
	if a.Has(key) {
		return a.Int(key)
	}
	return other
}

// NumOr returns the argument, or other when it was not given.
func (a Args) NumOr(key string, other float64) float64 {
	if a.Has(key) {
		return a.Num(key)
	}
	return other
}

// Bool returns a boolean argument or false.
func (a Args) Bool(key string) bool { b, _ := a[key].(bool); return b }

// BoolOr returns the argument, or other when it was not given.
func (a Args) BoolOr(key string, other bool) bool {
	if a.Has(key) {
		return a.Bool(key)
	}
	return other
}

// List returns an array argument.
func (a Args) List(key string) []any { l, _ := a[key].([]any); return l }

// Obj returns an object argument.
func (a Args) Obj(key string) Args { m, _ := a[key].(map[string]any); return m }

// Objects returns the objects of an array argument.
func (a Args) Objects(key string) []Args {
	var out []Args
	for _, v := range a.List(key) {
		if m, ok := v.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// Strings returns the strings of an array argument.
func (a Args) Strings(key string) []string {
	var out []string
	for _, v := range a.List(key) {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// Decode copies an argument into a typed value.
func (a Args) Decode(key string, into any) error {
	data, err := json.Marshal(a[key])
	if err == nil {
		err = json.Unmarshal(data, into)
	}
	if err != nil {
		return Failf("%s: %v", key, err)
	}
	return nil
}
