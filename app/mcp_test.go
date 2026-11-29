//go:build !js

package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/mcp"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func mcpCall(t *testing.T, r *mcp.Registry, name string, args any) *mcp.Result {
	t.Helper()
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	result, ok := r.Call(name, raw).(*mcp.Result)
	if !ok {
		t.Fatalf("%s: unexpected result", name)
	}
	return result
}

func mcpText(t *testing.T, r *mcp.Registry, name string, args any) string {
	t.Helper()
	result := mcpCall(t, r, name, args)
	if result.IsError {
		t.Fatalf("%s: %s", name, result.Content[0].Text)
	}
	return result.Content[0].Text
}

func TestMCPServerAndDialog(t *testing.T) {
	dir, err := os.MkdirTemp("../build", "mcp-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	a := New(nil)
	h := newSmokeHarness(t, a)
	a.mcp.registry = a.newMCPRegistry()
	a.mcp.server = mcp.New(mcp.Options{ConfigDir: dir, Version: "test", Emit: a.mcp.registry.Emit})
	if _, err := a.mcp.server.Configure(mcp.Config{Enabled: true, Port: 47990}); err != nil {
		t.Fatal(err)
	}
	defer a.StopMCP()
	if err := a.mcp.registry.Serve(a.mcp.server); err != nil {
		t.Fatal(err)
	}
	status := a.mcp.server.Status()
	post := func(body string) string {
		req, err := http.NewRequest(http.MethodPost, status.URL, bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+status.Token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if got := post(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`); !strings.Contains(got, "app_get_state") {
		t.Fatalf("tools/list %.300s", got)
	}
	if got := post(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"app_get_state","arguments":{}}}`); !strings.Contains(got, "untitled.nw") {
		t.Fatalf("tools/call %.600s", got)
	}
	a.mcp.stale.Store(true)
	h.frame()
	b := ui.DebugRects()["titlebar:tbMcp"]
	h.click((b[0]+b[2])/2, (b[1]+b[3])/2)
	h.frame()
	h.frame()
	if !a.mcp.open {
		t.Fatal("dialog closed")
	}
	renderTo(t, a, "mcp-dialog")
}

func TestMCPAppAndFileTools(t *testing.T) {
	dir, err := os.MkdirTemp("../build", "mcp-fs")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	target := root + "/" + dir + "/a.txt"
	a := New(nil)
	newSmokeHarness(t, a).frame()
	r := a.newMCPRegistry()
	mcpText(t, r, "fs_write_file", map[string]any{"path": target, "content": "showimg(1);\n"})
	if got := mcpText(t, r, "fs_read_file", map[string]any{"path": target}); !strings.Contains(got, "showimg") {
		t.Fatal(got)
	}
	if got := mcpText(t, r, "fs_search_text", map[string]any{"path": root + "/" + dir, "query": "SHOWIMG"}); !strings.Contains(got, `"matches":1`) {
		t.Fatal(got)
	}
	mcpText(t, r, "app_open_tool", map[string]any{"tool": "beautify"})
	mcpText(t, r, "app_switch_tab", map[string]any{"tab": "level"})
	if shot := mcpCall(t, r, "app_screenshot", map[string]any{}); shot.IsError || len(shot.Content) != 2 || shot.Content[1].Type != "image" {
		t.Fatalf("%+v", shot.Content[0])
	}
	mcpText(t, r, "app_close_tab", map[string]any{"tab": "beautify"})
	mcpText(t, r, "fs_delete_file", map[string]any{"path": target})
}
