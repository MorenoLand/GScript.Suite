//go:build !js

package app

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"gioui.org/io/clipboard"
	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/mcp"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type mcpHost struct {
	server        *mcp.Server
	registry      *mcp.Registry
	stale         atomic.Bool
	status        mcp.Status
	open, remote  bool
	enabled       bool
	scroll, max   int
	remoteMessage string
	copied        string
	ids           map[*Doc]string
	nextID        int
}

// RunStdioBridge serves MCP over stdio for clients that start a command, and reports whether it was asked to.
func RunStdioBridge() bool {
	for _, arg := range os.Args[1:] {
		if arg != "--mcp-stdio" {
			continue
		}
		logger := log.New(os.Stderr, "", 0)
		if err := mcp.RunStdio(context.Background(), os.Stdin, os.Stdout, mcp.StdioOptions{Launch: mcp.LaunchSelf, Logf: logger.Printf}); err != nil {
			logger.Printf("gsuite mcp: %v", err)
			os.Exit(1)
		}
		return true
	}
	return false
}

func (a *App) newMCPRegistry() *mcp.Registry {
	r := mcp.NewRegistry()
	r.Guard = func(run func()) {
		a.mu.Lock()
		defer a.invalidate()
		defer a.mu.Unlock()
		run()
	}
	r.Changed = func() {
		a.mcp.stale.Store(true)
		a.invalidate()
	}
	a.registerAppTools(r)
	return r
}

func (a *App) invalidate() {
	if a.win != nil {
		a.win.Invalidate()
	}
}

// StartMCP starts the embedded MCP server.
func (a *App) StartMCP() {
	a.mcp.registry = a.newMCPRegistry()
	a.mcp.server = mcp.New(mcp.Options{Name: "gsuite", Title: "GSuite", Version: appVersion(), Emit: a.mcp.registry.Emit, Logf: log.Printf})
	if err := a.mcp.server.Start(); err != nil {
		log.Printf("mcp: %v", err)
	}
	if err := a.mcp.registry.Serve(a.mcp.server); err != nil {
		log.Printf("mcp: %v", err)
	}
	a.mcp.stale.Store(true)
}

// StopMCP stops the embedded MCP server.
func (a *App) StopMCP() {
	if a.mcp.server != nil {
		a.mcp.server.Stop()
	}
}

func (a *App) mcpStatus() mcp.Status {
	if a.mcp.server == nil {
		return mcp.Status{}
	}
	if a.mcp.stale.Swap(false) {
		a.mcp.status = a.mcp.server.Status()
	}
	return a.mcp.status
}

func (a *App) mcpButtons() []utilBtn {
	s := a.mcpStatus()
	col, tip := rgb(0x777777), "MCP server: off"
	switch {
	case s.Error != "":
		col, tip = rgb(0xff7b72), "MCP server: "+s.Error
	case s.Running:
		col, tip = rgb(0x56d364), "MCP server: "+s.URL
		if s.Client != "" {
			tip += " (last client: " + s.Client + ")"
		}
		if a.mcp.registry != nil {
			if _, busy := a.mcp.registry.Recent(0); busy > 0 {
				col = rgb(0xffa657)
			}
		}
	}
	return []utilBtn{{"tbMcp", assets.IconTinted("mcp", 64, col), tip, 15, true, a.toggleMCP}}
}

func (a *App) closeMCP() { a.mcp.open = false }

func (a *App) mcpOpen() bool { return a.mcp.open }

func (a *App) toggleMCP() {
	if a.mcp.open {
		a.mcp.open = false
		return
	}
	a.closeModals()
	a.mcp.open, a.mcp.scroll, a.mcp.remoteMessage, a.mcp.copied = true, 0, "", ""
	a.mcp.stale.Store(true)
	s := a.mcpStatus()
	a.mcp.enabled, a.mcp.remote = s.Enabled, s.RemoteControl.Enabled
	for _, id := range []string{"mcp.port", "mcp.token", "mcp.program"} {
		delete(a.inputs, id)
	}
}

func (a *App) drawMCP(c *ui.Context, window image.Rectangle) {
	if !a.mcp.open {
		return
	}
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	a.modalBlockOnly(c, window)
	s := a.mcpStatus()
	w := min(dp(560), window.Dx()*92/100)
	h := min(a.mcp.max+dp(92), window.Dy()*86/100)
	if a.mcp.max == 0 {
		h = window.Dy() * 86 / 100
		c.Gtx.Execute(op.InvalidateCmd{})
	}
	r := image.Rectangle{Max: image.Pt(w, h)}.Add(window.Min.Add(image.Pt((window.Dx()-w)/2, (window.Dy()-h)/2)))
	outside, reg := a.area("mcp.outside").Update(c.Gtx, window, pointer.CursorDefault)
	reg()
	if outside.Clicked {
		a.mcp.open = false
		return
	}
	_, block := a.area("mcp.box").Update(c.Gtx, r, pointer.CursorDefault)
	block()
	ui.MarkRect("mcp.dialog", r)
	ui.Fill(c.Ops(), r, a.theme.DialogBg)
	ui.Stroke(c.Ops(), r, 2, rgb(0x1a1a1a))
	c.TextMid(image.Rect(r.Min.X+dp(16), r.Min.Y+dp(2), r.Max.X, r.Min.Y+dp(40)), "MCP Server", 13, rgb(0xc0c0c0), ui.AlignStart)
	body := image.Rect(r.Min.X+dp(2), r.Min.Y+dp(40), r.Max.X-dp(2), r.Max.Y-dp(50))
	left, right := body.Min.X+dp(12), body.Max.X-dp(14)
	ui.WithClip(c.Ops(), body, func() {
		y := body.Min.Y + dp(12) - a.mcp.scroll
		grey, faint, ink := rgb(0xaaaaaa), rgb(0x888888), c.Th.Text
		measure := func(text string, font string) int {
			return c.Fonts.Measure(c.Gtx, text, 12, font, 1<<20, ui.AlignStart).X
		}
		line := func(parts ...any) {
			x := left
			for i := 0; i+1 < len(parts); i += 2 {
				text, col := parts[i].(string), parts[i+1].(color.NRGBA)
				c.TextMid(image.Rect(x, y, right, y+dp(18)), text, 12, col, ui.AlignStart)
				x += measure(text, c.Metrics.FontName)
			}
			y += dp(18)
		}
		note := func(text string, col color.NRGBA) {
			for _, row := range c.Fonts.WrapFast(c.Gtx, text, 12, c.Metrics.FontName, right-left) {
				line(row, col)
			}
		}
		button := func(id, label string, br image.Rectangle) bool {
			ui.MarkRect(id, br)
			info, reg := a.area(id).Update(c.Gtx, br, pointer.CursorPointer)
			bg := rgb(0x3a3a3a)
			if info.Hover {
				bg = rgb(0x454545)
			}
			ui.Fill(c.Ops(), br, bg)
			ui.Stroke(c.Ops(), br, 1, rgb(0x0a0a0a))
			ui.Fill(c.Ops(), image.Rect(br.Min.X, br.Min.Y, br.Max.X, br.Min.Y+1), rgb(0x555555))
			ui.Fill(c.Ops(), image.Rect(br.Min.X, br.Min.Y, br.Min.X+1, br.Max.Y), rgb(0x555555))
			c.TextMid(br, label, 12, rgb(0xdddddd), ui.AlignCenter)
			reg()
			return info.Clicked && a.area(id).LastPos().In(body)
		}
		check := func(id, label string, x int, value *bool) int {
			cr := image.Rect(x, y, x+dp(20)+measure(label, c.Metrics.FontName), y+dp(24))
			*value = c.Checkbox(a.bs(id), cr, label, *value)
			return cr.Max.X + dp(14)
		}
		field := func(id, text, hint string, fr image.Rectangle) string {
			value, _ := c.InputSized(a.input(id), fr, text, hint, 12, 8)
			return strings.TrimSpace(value)
		}
		switch {
		case s.Error != "":
			note(s.Error, rgb(0xff7b72))
		case s.Running:
			line("Running", rgb(0x56d364), " at "+s.URL, ink)
		default:
			line("Off", grey)
		}
		y += dp(4)
		client := "no agent has connected yet"
		if s.Client != "" {
			client = "last client: " + s.Client
		}
		line(fmt.Sprintf("%d tools · %s", s.Tools, client), grey)
		y += dp(12)
		x := check("mcp.enabled", "Enabled", left, &a.mcp.enabled)
		c.TextMid(image.Rect(x, y, right, y+dp(24)), "Port", 12, ink, ui.AlignStart)
		x += measure("Port", c.Metrics.FontName) + dp(6)
		port := field("mcp.port", strconv.Itoa(s.Port), "", image.Rect(x, y, x+dp(70), y+dp(24)))
		x += dp(84)
		c.TextMid(image.Rect(x, y, right, y+dp(24)), "Token", 12, ink, ui.AlignStart)
		x += measure("Token", c.Metrics.FontName) + dp(6)
		token := field("mcp.token", s.Token, "required", image.Rect(x, y, right-dp(76), y+dp(24)))
		if button("mcp.apply", "Apply", image.Rect(right-dp(62), y, right, y+dp(24))) && a.mcp.server != nil {
			cfg := a.mcp.server.Config()
			cfg.Enabled, cfg.Port, cfg.Token = a.mcp.enabled, 0, token
			cfg.Port, _ = strconv.Atoi(port)
			if _, err := a.mcp.server.Configure(cfg); err != nil {
				a.status = err.Error()
			}
			a.mcp.stale.Store(true)
			delete(a.inputs, "mcp.port")
			delete(a.inputs, "mcp.token")
		}
		y += dp(30)
		note("The server only accepts connections from programs on this computer. Every client must send the token as a Bearer authorization header.", faint)
		snippet := func(id, label, text string) {
			y += dp(10)
			line(label, grey)
			y += dp(4)
			var rows []string
			for _, raw := range strings.Split(text, "\n") {
				for raw != "" {
					n := len(raw)
					for n > 1 && measure(raw[:n], "monospace") > right-left-dp(90) {
						n--
					}
					rows = append(rows, raw[:n])
					raw = raw[n:]
				}
			}
			box := image.Rect(left, y, right-dp(66), y+len(rows)*dp(15)+dp(12))
			ui.Fill(c.Ops(), box, rgb(0x1a1a1a))
			ui.Stroke(c.Ops(), box, 1, rgb(0x3a3a3a))
			for i, row := range rows {
				c.TextFont(image.Rect(box.Min.X+dp(8), box.Min.Y+dp(6)+i*dp(15), box.Max.X, box.Min.Y+dp(21)+i*dp(15)), row, 11, "monospace", ink, ui.AlignStart)
			}
			caption := "Copy"
			if a.mcp.copied == id {
				caption = "Copied"
			}
			if button(id, caption, image.Rect(right-dp(60), y, right, y+dp(24))) {
				c.Gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(text))})
				a.mcp.copied = id
			}
			y = box.Max.Y
		}
		if s.Running {
			snippet("mcp.copy.claude", "Claude Code", fmt.Sprintf("claude mcp add --transport http gsuite %s --header \"Authorization: Bearer %s\"", s.URL, s.Token))
			snippet("mcp.copy.http", "Clients that connect over HTTP", s.URL+"\nAuthorization: Bearer "+s.Token)
		}
		exe, err := os.Executable()
		if err != nil {
			exe = "GSuite2"
		}
		stdio, _ := json.MarshalIndent(map[string]any{"mcpServers": map[string]any{"gsuite": struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		}{exe, []string{"--mcp-stdio"}}}}, "", "  ")
		snippet("mcp.copy.stdio", "Clients that start a command (Claude Desktop, Cursor, ...)", string(stdio))
		y += dp(14)
		ui.Fill(c.Ops(), image.Rect(left, y, right, y+1), rgb(0x2a2a2a))
		y += dp(10)
		line("Remote Control", rgb(0xc0c0c0))
		y += dp(4)
		note("Also gives agents the tools of Remote Control (rc_...), so what they build here can be sent to the game server Remote Control is connected to. Those tools act on the live server. Remote Control decides what is allowed and asks you before a change: see its Options > MCP, which must be turned on there too.", faint)
		y += dp(8)
		x = check("mcp.rc.enabled", "Offer Remote Control's tools", left, &a.mcp.remote)
		rc := s.RemoteControl
		c.TextMid(image.Rect(x, y, right, y+dp(24)), "Program", 12, ink, ui.AlignStart)
		x += measure("Program", c.Metrics.FontName) + dp(6)
		hint := rc.Resolved
		if hint == "" {
			hint = "found automatically"
		}
		program := field("mcp.program", rc.Command, hint, image.Rect(x, y, right-dp(76), y+dp(24)))
		if button("mcp.rc.apply", "Apply", image.Rect(right-dp(62), y, right, y+dp(24))) {
			a.applyRemoteControl(a.mcp.remote, program)
		}
		y += dp(30)
		switch {
		case a.mcp.remoteMessage != "":
			note(a.mcp.remoteMessage, rgb(0xff7b72))
		case !rc.Enabled:
			line("Off", grey)
		case rc.Connected:
			busy := ""
			if rc.Busy {
				busy = " · waiting for Remote Control"
			}
			line("Connected", rgb(0x56d364), fmt.Sprintf(" · %d tools%s", len(rc.Tools), busy), ink)
		case rc.Error != "":
			note(rc.Error, rgb(0xff7b72))
		default:
			line("Not connected yet: it connects when an agent first asks", grey)
		}
		y += dp(12)
		line("Recent tool calls", grey)
		y += dp(4)
		var recent []mcp.Activity
		if a.mcp.registry != nil {
			recent, _ = a.mcp.registry.Recent(8)
		}
		list := image.Rect(left, y, right, y+max(1, len(recent))*dp(20)+dp(8))
		ui.Fill(c.Ops(), list, rgb(0x1a1a1a))
		ui.Stroke(c.Ops(), list, 1, rgb(0x3a3a3a))
		if len(recent) == 0 {
			c.TextFont(image.Rect(list.Min.X+dp(8), list.Min.Y+dp(7), list.Max.X, list.Max.Y), "None yet", 11, "monospace", rgb(0x777777), ui.AlignStart)
		}
		for i, entry := range recent {
			row := image.Rect(list.Min.X+dp(8), list.Min.Y+dp(6)+i*dp(20), list.Max.X-dp(8), list.Min.Y+dp(26)+i*dp(20))
			state, col := "ok", rgb(0x56d364)
			if !entry.OK {
				state, col = "failed", rgb(0xff7b72)
			}
			c.TextFont(row, state, 11, "monospace", col, ui.AlignStart)
			c.TextFont(image.Rect(row.Min.X+dp(52), row.Min.Y, row.Max.X, row.Max.Y), entry.Tool, 11, "monospace", ink, ui.AlignStart)
			c.TextFont(row, fmt.Sprintf("%d ms", entry.Ms), 11, "monospace", faint, ui.AlignEnd)
		}
		a.mcp.max = list.Max.Y + dp(14) + a.mcp.scroll - body.Min.Y
	})
	delta, wheel := a.area("mcp.scroll").UpdateScroll(c.Gtx, body)
	wheel()
	a.mcp.scroll = max(0, min(a.mcp.scroll+delta, a.mcp.max-body.Dy()))
	a.scrollBar(c, "mcp.bar", body, &a.mcp.scroll, a.mcp.max)
	ui.Fill(c.Ops(), image.Rect(r.Min.X+dp(2), r.Max.Y-dp(50), r.Max.X-dp(2), r.Max.Y-dp(49)), rgb(0x0a0a0a))
	c.TextMid(image.Rect(r.Min.X+dp(14), r.Max.Y-dp(49), r.Max.X-dp(90), r.Max.Y-dp(2)), "Lets AI agents drive GSuite. See docs/mcp.md.", 12, rgb(0x888888), ui.AlignStart)
	if c.Button(a.bs("mcp.close"), image.Rect(r.Max.X-dp(80), r.Max.Y-dp(38), r.Max.X-dp(14), r.Max.Y-dp(12)), "Close", ui.ButtonOptions{}) {
		a.mcp.open = false
	}
}

func (a *App) applyRemoteControl(enabled bool, command string) {
	server := a.mcp.server
	if server == nil {
		return
	}
	a.mcp.remoteMessage = ""
	if enabled {
		if err := mcp.CheckRemoteControlPath(command); err != nil {
			a.mcp.remoteMessage = err.Error()
			return
		}
	}
	cfg := server.Config()
	cfg.RemoteControl = mcp.RemoteControlConfig{Enabled: enabled, Command: command}
	go func() {
		start := time.Now()
		if _, err := server.Configure(cfg); err != nil {
			log.Printf("mcp: %v", err)
		}
		if enabled {
			server.RemoteStatus(true)
		}
		log.Printf("mcp: Remote Control configured in %s", time.Since(start).Round(time.Millisecond))
		a.mcp.stale.Store(true)
		a.invalidate()
	}()
}

func rgb(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}
