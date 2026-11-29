//go:build !js

package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/MorenoLand/GScript.Suite2/fsutil"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/mcp"
)

const (
	rcWait         = 16 * time.Minute
	rcDisabled     = -32001
	rcDeclined     = -32002
	rcOutOfScope   = -32003
	rcUnavailable  = -32602
	rcMaxDownloads = 200
	rcMaxReadBytes = 8 * 1024 * 1024
	rcStagePrefix  = "gsuite-upload-"
	rcStageMarker  = ".gsuite-upload"
)

var rcPermissions = map[string]string{"read": `"Allow read-only tools"`, "write": `"Allow file and script writes"`, "server": `"Allow server and game mutations"`}

var rcToolRe = regexp.MustCompile(`^rc_[a-z0-9_]+$`)

var rcDriveRe = regexp.MustCompile(`^[A-Za-z]:`)

var rcLevelRe = regexp.MustCompile(`(?i)\.(nw|graal|zelda)$`)

type rcAnswer struct {
	raw  *mcp.Result
	text string
	code int
}

func (r rcAnswer) into(v any) { json.Unmarshal([]byte(r.text), v) }

type rcFile struct {
	path, name, folder, to, state, message string
	size                                   int64
}

type rcFolder struct{ folder, names string }

func (f rcFile) describe() map[string]any {
	out := map[string]any{"file": filepath.ToSlash(f.path), "to": f.to, "bytes": f.size, "outcome": f.state}
	if f.message != "" {
		out["message"] = f.message
	}
	return out
}

func rcExplain(tool string, code int, message string) string {
	switch {
	case code == rcDisabled:
		return fmt.Sprintf(`%s: %s. Only the user can turn it on: "Enable local MCP integration" in Remote Control under Options > MCP.`, tool, message)
	case code == rcDeclined:
		return fmt.Sprintf("The request was declined in Remote Control (%s: %s). Nothing was changed. Do not repeat it or try another way round: tell the user and ask what they want.", tool, message)
	case code == rcOutOfScope:
		return fmt.Sprintf("%s: %s. Remote Control only lets agents work on the server named in its MCP options.", tool, message)
	case code == rcUnavailable && strings.Contains(strings.ToLower(message), "unavailable or disabled by mcp scope"):
		return fmt.Sprintf("%s: %s. The tool exists only while its permission is ticked in Remote Control under Options > MCP, which only the user can do; remote_status lists the tools that are available.", tool, message)
	}
	return tool + ": " + message
}

// mcpRC runs one of Remote Control's tools.
func (a *App) mcpRC(tool string, args any) (rcAnswer, error) {
	if a.mcp.server == nil {
		return rcAnswer{}, mcp.Failf("The Remote Control bridge is not running.")
	}
	if args == nil {
		args = map[string]any{}
	}
	encoded, err := json.Marshal(args)
	if err != nil {
		return rcAnswer{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), rcWait)
	defer cancel()
	var reply struct {
		Result *mcp.Result `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(a.mcp.server.RemoteCallJSON(ctx, tool, string(encoded))), &reply); err != nil {
		return rcAnswer{}, mcp.Failf("%s: Remote Control gave an unreadable answer.", tool)
	}
	if reply.Error != nil {
		return rcAnswer{code: reply.Error.Code}, mcp.Failf("%s", rcExplain(tool, reply.Error.Code, reply.Error.Message))
	}
	out := rcAnswer{raw: reply.Result}
	if out.raw == nil {
		out.raw = &mcp.Result{Content: []mcp.Part{}}
	}
	var texts []string
	for _, part := range out.raw.Content {
		if part.Type == "text" {
			texts = append(texts, part.Text)
		}
	}
	if out.text = strings.Join(texts, "\n"); out.raw.IsError {
		return out, mcp.Failf("%s: %s", tool, mcpDefault(out.text, "Remote Control reported a failure"))
	}
	return out, nil
}

func (a *App) mcpBridge() (mcp.RemoteStatus, error) {
	if a.mcp.server == nil {
		return mcp.RemoteStatus{}, mcp.Failf("The Remote Control bridge is not running.")
	}
	status := a.mcp.server.RemoteStatus(true)
	switch {
	case !status.Enabled:
		return status, mcp.Failf("The Remote Control bridge is turned off. Only the user can turn it on: in GSuite, the MCP button in the title bar, under Remote Control.")
	case !status.Connected:
		return status, mcp.Failf("Remote Control cannot be reached: %s.", mcpDefault(status.Error, "it did not answer"))
	}
	return status, nil
}

func rcNeed(status mcp.RemoteStatus, tool, permission string) error {
	if !slices.Contains(status.Tools, tool) {
		return mcp.Failf("Remote Control does not offer %s. The user has to tick %s in Remote Control under Options > MCP.", tool, rcPermissions[permission])
	}
	return nil
}

func (a *App) mcpPickServer(server string) (string, error) {
	answer, err := a.mcpRC("rc_list_connections", nil)
	if err != nil {
		return "", err
	}
	var connections []string
	answer.into(&connections)
	switch {
	case len(connections) == 0:
		return "", mcp.Failf("Remote Control is not connected to a server. The user connects in Remote Control (or rc_connect_server, when the Login permission is ticked).")
	case server != "":
		if i := slices.IndexFunc(connections, func(c string) bool { return strings.EqualFold(c, server) }); i >= 0 {
			return connections[i], nil
		}
		return "", mcp.Failf("Remote Control is not connected to %q. Connected: %s.", server, strings.Join(connections, ", "))
	case len(connections) > 1:
		return "", mcp.Failf("Remote Control is connected to several servers: %s. Say which one with server.", strings.Join(connections, ", "))
	}
	return connections[0], nil
}

func rcSlashes(value string) string { return strings.ReplaceAll(value, `\`, "/") }

func rcUnsafe(value string) bool {
	name := strings.TrimLeft(rcSlashes(value), "/")
	return rcDriveRe.MatchString(name) || slices.ContainsFunc(strings.Split(name, "/"), func(p string) bool {
		return strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") || strings.Contains(p, ":")
	})
}

func rcFolderName(value string) string { return strings.Trim(rcSlashes(value), "/") + "/" }

func rcWildcard(pattern, name string) bool {
	expr := strings.NewReplacer(`\*`, ".*", `\?`, ".").Replace(regexp.QuoteMeta(pattern))
	return regexp.MustCompile("(?i)^" + expr + "$").MatchString(name)
}

func rcDestination(name string, folders []rcFolder, wanted string) (string, error) {
	var writable []string
	for _, f := range folders {
		writable = append(writable, f.folder+f.names)
	}
	listed := mcpDefault(strings.Join(writable, ", "), "nothing")
	if wanted != "" {
		folder := rcFolderName(wanted)
		for _, f := range folders {
			if strings.EqualFold(f.folder, folder) && rcWildcard(f.names, name) {
				return f.folder, nil
			}
		}
		return "", mcp.Failf("The account may not write %s to %s. Writable: %s.", name, folder, listed)
	}
	literal := func(f rcFolder) int { return len(strings.NewReplacer("*", "", "?", "").Replace(f.names)) }
	best, chosen := -1, []string{}
	for _, f := range folders {
		if !rcWildcard(f.names, name) {
			continue
		}
		if n := literal(f); n > best {
			best, chosen = n, []string{f.folder}
		} else if n == best && !slices.Contains(chosen, f.folder) {
			chosen = append(chosen, f.folder)
		}
	}
	switch {
	case len(chosen) == 0:
		return "", mcp.Failf("No folder the account may write to takes %s. Writable: %s.", name, listed)
	case len(chosen) > 1:
		return "", mcp.Failf("%s could go to %s. Say which with folder.", name, strings.Join(chosen, " or "))
	}
	return chosen[0], nil
}

func rcMembers(data []byte) (names []string) {
	gm, err := levelfmt.ParseGMap(data)
	if err != nil {
		return nil
	}
	for _, row := range gm.Grid() {
		for _, name := range row {
			if name != "" && !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

func rcCollect(paths []string, includeMembers bool) (found []rcFile, notes []string, err error) {
	notes = []string{}
	add := func(target, why string) error {
		if !filepath.IsAbs(target) {
			return mcp.Failf("files must be an absolute path.")
		}
		target = filepath.Clean(target)
		info, err := os.Stat(target)
		if err != nil || info.IsDir() {
			if why != "" {
				why = " (" + why + ")"
			}
			return mcp.Failf("No such file: %s%s. Save it first (level_save, gani_save).", target, why)
		}
		if i := slices.IndexFunc(found, func(f rcFile) bool { return strings.EqualFold(f.name, info.Name()) }); i >= 0 {
			if found[i].path != target {
				return mcp.Failf("Two files are named %s: %s and %s. A server folder holds one of each name.", info.Name(), found[i].path, target)
			}
			return nil
		}
		found = append(found, rcFile{path: target, name: info.Name(), size: info.Size()})
		return nil
	}
	for _, target := range paths {
		if err := add(target, ""); err != nil {
			return nil, nil, err
		}
		if !includeMembers || !strings.EqualFold(filepath.Ext(target), ".gmap") {
			continue
		}
		data, err := os.ReadFile(target)
		if err != nil {
			return nil, nil, mcp.Failf("Could not read %s: %s", target, err.Error())
		}
		members := rcMembers(data)
		if len(members) == 0 {
			notes = append(notes, filepath.Base(target)+" does not list its levels, so none were added: name them in files.")
		}
		for _, member := range members {
			if err := add(filepath.Join(filepath.Dir(target), member), "a level of "+filepath.Base(target)); err != nil {
				return nil, nil, err
			}
		}
	}
	return found, notes, nil
}

func rcStage(root string, planned []rcFile) (string, error) {
	folder := filepath.Join(root, rcStagePrefix+strconv.FormatInt(time.Now().UnixMilli(), 36))
	err := fsutil.WriteFile(filepath.Join(folder, rcStageMarker), []byte("Files GSuite is handing to Remote Control. Safe to delete.\n"))
	base := filepath.Join(folder, "files")
	for _, file := range planned {
		if err != nil {
			break
		}
		target := filepath.Join(base, filepath.FromSlash(file.to))
		if rcUnsafe(file.to) || !strings.HasPrefix(target, base+string(filepath.Separator)) {
			err = fmt.Errorf("%s would be staged outside the staging folder", file.to)
			break
		}
		var data []byte
		if data, err = os.ReadFile(file.path); err == nil {
			err = fsutil.WriteFile(target, data)
		}
	}
	if err != nil {
		rcUnstage(folder)
		return "", mcp.Failf("The files could not be staged: %s", err.Error())
	}
	return folder, nil
}

// rcUnstage deletes a staging folder, refusing any folder not created for that purpose.
func rcUnstage(folder string) {
	info, err := os.Lstat(folder)
	marker, markerErr := os.Lstat(filepath.Join(folder, rcStageMarker))
	if strings.HasPrefix(filepath.Base(folder), rcStagePrefix) && err == nil && info.IsDir() && markerErr == nil && marker.Mode().IsRegular() {
		os.RemoveAll(folder)
	}
}

type rcEntry struct {
	Name      string   `json:"name"`
	Path      string   `json:"path"`
	Directory bool     `json:"directory"`
	Size      *float64 `json:"size"`
}

func (a *App) mcpListFiles(args map[string]any) ([]rcEntry, error) {
	answer, err := a.mcpRC("rc_list_files", args)
	var listed struct {
		Files []rcEntry `json:"files"`
	}
	answer.into(&listed)
	return listed.Files, err
}

func (a *App) mcpReadRemote(target, server string) ([]byte, *float64, error) {
	answer, err := a.mcpRC("rc_read_file", map[string]any{"path": target, "encoding": "base64", "server": server})
	if err != nil {
		return nil, nil, err
	}
	var read struct {
		Base64 *string  `json:"base64"`
		Size   *float64 `json:"size"`
	}
	answer.into(&read)
	if read.Base64 == nil {
		return nil, nil, mcp.Failf("rc_read_file: no content came back for %s", target)
	}
	data, err := base64.StdEncoding.DecodeString(*read.Base64)
	if err != nil {
		return nil, nil, mcp.Failf("rc_read_file: the content of %s could not be decoded", target)
	}
	return data, read.Size, nil
}

func (a *App) mcpCompare(server string, planned []rcFile, canRead bool) error {
	listings := map[string][]rcEntry{}
	for i := range planned {
		file := &planned[i]
		entries, ok := listings[file.folder]
		if !ok {
			var err error
			if entries, err = a.mcpListFiles(map[string]any{"folder": file.folder, "server": server}); err != nil {
				return err
			}
			listings[file.folder] = entries
		}
		at := slices.IndexFunc(entries, func(e rcEntry) bool { return !e.Directory && strings.EqualFold(e.Name, file.name) })
		if at < 0 {
			file.state = "new"
			continue
		}
		file.to, file.state = file.folder+entries[at].Name, "changed"
		switch size := entries[at].Size; {
		case size == nil || int64(*size) != file.size:
			if size != nil {
				file.message = fmt.Sprintf("the server's copy is %d bytes", int64(*size))
			}
		case !canRead || file.size > rcMaxReadBytes:
			file.message = "same size as the server's copy; the contents were not compared"
		default:
			remote, _, err := a.mcpReadRemote(file.to, server)
			if err != nil {
				return err
			}
			local, err := os.ReadFile(file.path)
			if err == nil && bytes.Equal(remote, local) {
				file.state = "unchanged"
			}
		}
	}
	return nil
}

func (a *App) registerRemoteTools(r *mcp.Registry) {
	r.Unlocked("remote_status", func(args mcp.Args) (any, error) {
		if a.mcp.server == nil {
			return nil, mcp.Failf("The Remote Control bridge is not running.")
		}
		status := a.mcp.server.RemoteStatus(true)
		report := map[string]any{"enabled": status.Enabled, "connected": status.Connected, "tools": status.Tools}
		switch {
		case !status.Enabled:
			report["message"] = "The bridge is turned off. Only the user can turn it on: in GSuite, the MCP button in the title bar, under Remote Control."
			return report, nil
		case !status.Connected:
			report["message"] = fmt.Sprintf("Remote Control cannot be reached: %s.", mcpDefault(status.Error, "it did not answer"))
			return report, nil
		}
		if tool := args.Str("tool"); tool != "" {
			definition := a.mcp.server.RemoteTool(tool)
			if definition == "" {
				return nil, mcp.Failf("Remote Control offers no tool named %q right now. Available: %s.", tool, mcpDefault(strings.Join(status.Tools, ", "), "none"))
			}
			report["tool"] = json.RawMessage(definition)
		}
		asks := "Remote Control asks its user before a change, except script types they set to always allow; a call waits for that answer."
		for name, key := range map[string]string{"rc_status": "remote_control", "rc_list_connections": "servers"} {
			if !slices.Contains(status.Tools, name) {
				continue
			}
			answer, err := a.mcpRC(name, nil)
			if err != nil {
				return nil, err
			}
			var value any
			answer.into(&value)
			report[key] = value
		}
		if control, ok := report["remote_control"].(map[string]any); ok && control["approvals"] == false {
			asks = "Approvals are OFF in Remote Control: nothing asks its user, and every change takes effect at once. Confirm each change with the user yourself before you make it."
		}
		report["message"] = "Every rc_* tool acts on a live server. Name the server in each call and read before you write. " + asks + ` Read the guide "remote-control" (app_get_guide) first.`
		return report, nil
	})
	r.Unlocked("remote_call", func(args mcp.Args) (any, error) {
		tool := args.Str("tool")
		if !rcToolRe.MatchString(tool) {
			return nil, mcp.Failf("%q is not a Remote Control tool: their names start with rc_. remote_status lists them.", tool)
		}
		if _, err := a.mcpBridge(); err != nil {
			return nil, err
		}
		answer, err := a.mcpRC(tool, map[string]any(args.Obj("arguments")))
		if err != nil {
			return nil, err
		}
		return answer.raw, nil
	})
	r.Unlocked("remote_upload", func(args mcp.Args) (any, error) {
		paths := args.Strings("files")
		if len(paths) == 0 {
			return nil, mcp.Failf("Give at least one file.")
		}
		status, err := a.mcpBridge()
		if err == nil {
			err = rcNeed(status, "rc_list_files", "read")
		}
		if err == nil {
			err = rcNeed(status, "rc_import", "write")
		}
		if err != nil {
			return nil, err
		}
		planned, notes, err := rcCollect(paths, args.BoolOr("include_members", true))
		if err != nil {
			return nil, err
		}
		server, err := a.mcpPickServer(args.Str("server"))
		if err != nil {
			return nil, err
		}
		answer, err := a.mcpRC("rc_session_info", map[string]any{"server": server})
		if err != nil {
			return nil, err
		}
		var session struct {
			Authenticated *bool `json:"authenticated"`
			Limit         int64 `json:"maxUploadFileSize"`
		}
		answer.into(&session)
		if session.Authenticated != nil && !*session.Authenticated {
			return nil, mcp.Failf("Remote Control is not logged in to %s.", server)
		}
		if answer, err = a.mcpRC("rc_list_files", map[string]any{"server": server}); err != nil {
			return nil, err
		}
		var listed struct {
			Folders []struct {
				Folder   string `json:"folder"`
				Writable bool   `json:"writable"`
				Pattern  string `json:"pattern"`
			} `json:"folders"`
		}
		answer.into(&listed)
		var folders []rcFolder
		for _, entry := range listed.Folders {
			if entry.Writable && !rcUnsafe(entry.Folder) {
				pattern := rcSlashes(mcpDefault(entry.Pattern, entry.Folder+"*"))
				folders = append(folders, rcFolder{rcFolderName(entry.Folder), mcpDefault(pattern[strings.LastIndex(pattern, "/")+1:], "*")})
			}
		}
		for i := range planned {
			file := &planned[i]
			if session.Limit > 0 && file.size > session.Limit {
				return nil, mcp.Failf("%s is %d bytes; %s accepts files up to %d bytes.", file.name, file.size, server, session.Limit)
			}
			if file.folder, err = rcDestination(file.name, folders, args.Str("folder")); err != nil {
				return nil, err
			}
			file.to = file.folder + file.name
		}
		if err := a.mcpCompare(server, planned, slices.Contains(status.Tools, "rc_read_file")); err != nil {
			return nil, err
		}
		all, pending := []map[string]any{}, []rcFile{}
		for _, file := range planned {
			all = append(all, file.describe())
			if file.state != "unchanged" {
				pending = append(pending, file)
			}
		}
		if args.Bool("dry_run") {
			next := "The server already has these files."
			if len(pending) > 0 {
				next = "Call again without dry_run to send. Remote Control then asks its user to allow it."
			}
			return map[string]any{"server": server, "dry_run": true, "would_send": len(pending), "files": all, "notes": notes, "next": next}, nil
		}
		if len(pending) == 0 {
			return map[string]any{"server": server, "sent": 0, "files": all, "notes": notes, "message": "The server already has these files; nothing was sent."}, nil
		}
		if answer, err = a.mcpRC("rc_status", nil); err != nil {
			return nil, err
		}
		var control struct {
			Roots []string `json:"localRoots"`
		}
		answer.into(&control)
		if len(control.Roots) == 0 || !filepath.IsAbs(control.Roots[0]) {
			return nil, mcp.Failf(`Remote Control allows agents no local folder (its option "MCP file roots" is empty), so files cannot be handed to it. The user sets that in Remote Control under Options > MCP.`)
		}
		staging, err := rcStage(control.Roots[0], pending)
		if err != nil {
			return nil, err
		}
		defer rcUnstage(staging)
		if answer, err = a.mcpRC("rc_import", map[string]any{"localFolder": filepath.ToSlash(staging), "changedOnly": false, "kinds": []string{"file"}, "server": server, "timeoutSeconds": 120}); err != nil {
			return nil, err
		}
		var sent struct {
			OK    *bool `json:"ok"`
			Items []struct {
				Item    string `json:"item"`
				Outcome string `json:"outcome"`
				Message string `json:"message"`
				Backup  any    `json:"backup"`
			} `json:"items"`
		}
		answer.into(&sent)
		done, levels, changed, failed, backups := []map[string]any{}, []string{}, 0, 0, false
		for _, file := range planned {
			if file.state == "unchanged" {
				done = append(done, file.describe())
				continue
			}
			file.state, file.message = "unknown", ""
			var backup any
			for _, item := range sent.Items {
				if strings.EqualFold(item.Item, file.to) || strings.EqualFold(item.Item, "files/"+file.to) {
					file.state, file.message, backup = mcpDefault(item.Outcome, "unknown"), item.Message, item.Backup
				}
			}
			out := file.describe()
			if backup != nil && backup != "" && backup != false {
				out["backup"] = backup
			}
			switch file.state {
			case "created", "replaced":
				changed, backups = changed+1, backups || out["backup"] != nil
				if rcLevelRe.MatchString(file.to) {
					levels = append(levels, path.Base(file.to))
				}
			case "failed", "unknown":
				failed++
			}
			done = append(done, out)
		}
		result := map[string]any{"server": server, "ok": (sent.OK == nil || *sent.OK) && failed == 0, "sent": changed, "failed": failed, "files": done}
		if len(levels) > 0 && args.BoolOr("update_levels", true) {
			if !slices.Contains(status.Tools, "rc_update_levels") {
				notes = append(notes, fmt.Sprintf("The levels were sent but the server was not asked to reload them: rc_update_levels needs %s ticked in Remote Control. Players see the old levels until the server reloads them.", rcPermissions["server"]))
			} else if reply, err := a.mcpRC("rc_update_levels", map[string]any{"levels": levels, "server": server}); err == nil {
				result["reloaded"] = levels
			} else if reply.code == rcDeclined {
				notes = append(notes, "The files were sent, but reloading the levels was declined in Remote Control. Do not ask again: tell the user the levels are on the server and still need a reload.")
			} else {
				notes = append(notes, "The files were sent but the levels were not reloaded: "+err.Error())
			}
		}
		if failed > 0 {
			notes = append(notes, "Some files were not sent; the others were. The server can refuse a file without saying so: confirm with rc_list_files.")
		}
		if backups {
			notes = append(notes, "Replaced files were backed up by Remote Control: rc_backups lists them, rc_restore_backup puts one back.")
		}
		result["notes"] = notes
		return result, nil
	})
	r.Unlocked("remote_download", func(args mcp.Args) (any, error) {
		to, wanted, folder, query := args.Str("to"), args.Strings("files"), args.Str("folder"), args.Str("query")
		switch {
		case !filepath.IsAbs(to):
			return nil, mcp.Failf("to must be an absolute path.")
		case len(wanted) == 0 && folder == "":
			return nil, mcp.Failf("Say what to fetch: files, or a folder with a query.")
		case folder != "" && query == "":
			return nil, mcp.Failf(`Give a query with folder, e.g. "*.nw", so a whole server folder is not copied by accident.`)
		}
		status, err := a.mcpBridge()
		if err == nil {
			err = rcNeed(status, "rc_read_file", "read")
		}
		if err != nil {
			return nil, err
		}
		server, err := a.mcpPickServer(args.Str("server"))
		if err != nil {
			return nil, err
		}
		var targets []string
		sizes := map[string]float64{}
		for _, value := range wanted {
			target := strings.TrimLeft(rcSlashes(value), "/")
			if !strings.Contains(target, "/") || strings.HasSuffix(target, "/") {
				return nil, mcp.Failf(`%q is not a server path: give folder/name, e.g. "levels/start.nw".`, target)
			}
			targets = append(targets, target)
		}
		if folder != "" {
			if err := rcNeed(status, "rc_list_files", "read"); err != nil {
				return nil, err
			}
			entries, err := a.mcpListFiles(map[string]any{"folder": rcFolderName(folder), "query": query, "server": server})
			if err != nil {
				return nil, err
			}
			for _, entry := range entries {
				if entry.Directory {
					continue
				}
				target := mcpDefault(entry.Path, rcFolderName(folder)+entry.Name)
				targets = append(targets, target)
				if entry.Size != nil {
					sizes[target] = *entry.Size
				}
			}
		}
		unique, names := []string{}, map[string]string{}
		for _, target := range targets {
			name := strings.ToLower(path.Base(target))
			if other, ok := names[name]; ok {
				if other != target {
					return nil, mcp.Failf("%s and %s would both be saved as %s. Fetch them into different folders.", other, target, path.Base(target))
				}
				continue
			}
			names[name], unique = target, append(unique, target)
		}
		switch {
		case len(unique) == 0:
			what := "the given files"
			if folder != "" {
				what = rcFolderName(folder) + query
			}
			return nil, mcp.Failf("Nothing on %s matches %s.", server, what)
		case len(unique) > rcMaxDownloads:
			return nil, mcp.Failf("That is %d files; fetch at most %d at a time by narrowing the query.", len(unique), rcMaxDownloads)
		}
		done, saved := []map[string]any{}, []string{}
		for _, target := range unique {
			local := filepath.Join(to, path.Base(target))
			if rcUnsafe(path.Base(target)) || strings.Contains(path.Base(target), `\`) {
				done = append(done, map[string]any{"from": target, "outcome": "failed", "message": "That is not a file name."})
				continue
			}
			if _, err := os.Stat(local); err == nil && !args.Bool("overwrite") {
				done = append(done, map[string]any{"from": target, "file": filepath.ToSlash(local), "outcome": "kept", "message": "A local file of this name exists; pass overwrite: true to replace it."})
				continue
			}
			data, stated, err := a.mcpReadRemote(target, server)
			if err == nil {
				size, known := sizes[target]
				if stated != nil && !(known && len(data) >= rcMaxReadBytes && float64(len(data)) < size) {
					size, known = *stated, true
				}
				if known && float64(len(data)) != size {
					err = mcp.Failf("rc_read_file: only %d of %d bytes of %s came back (Remote Control returns at most %d bytes per answer). Nothing was saved.", len(data), int64(size), target, rcMaxReadBytes)
				}
			}
			if err == nil {
				err = mcpWrite(local, data)
			}
			if err != nil {
				if strings.HasPrefix(err.Error(), "The request was declined") {
					return nil, err
				}
				done = append(done, map[string]any{"from": target, "outcome": "failed", "message": err.Error()})
				continue
			}
			saved = append(saved, local)
			done = append(done, map[string]any{"from": target, "file": filepath.ToSlash(local), "bytes": len(data), "outcome": "saved"})
		}
		result := map[string]any{"server": server, "folder": filepath.ToSlash(filepath.Clean(to)), "saved": len(saved), "files": done}
		if !args.Bool("open") {
			return result, nil
		}
		var order, levels []string
		members := map[string]bool{}
		for _, file := range saved {
			if strings.EqualFold(filepath.Ext(file), ".gmap") {
				order = append(order, file)
				data, _ := os.ReadFile(file)
				for _, name := range rcMembers(data) {
					members[strings.ToLower(name)] = true
				}
			}
		}
		for _, file := range saved {
			if rcLevelRe.MatchString(file) && !members[strings.ToLower(filepath.Base(file))] {
				levels = append(levels, file)
			}
		}
		opened := []any{}
		for _, file := range append(order, levels...) {
			arguments, _ := json.Marshal(map[string]any{"path": file})
			answer, ok := r.Call("level_open", arguments).(*mcp.Result)
			if !ok || len(answer.Content) == 0 {
				continue
			}
			if answer.IsError {
				opened = append(opened, map[string]any{"file": filepath.ToSlash(file), "error": answer.Content[0].Text})
				continue
			}
			var parsed struct {
				Opened  map[string]any `json:"opened"`
				Already bool           `json:"already_open"`
			}
			json.Unmarshal([]byte(answer.Content[0].Text), &parsed)
			if parsed.Already && parsed.Opened != nil {
				parsed.Opened["already_open"], parsed.Opened["note"] = true, "This file was already open, and the editor still shows what it had before the download. Close it (level_close) and open it again to work on the downloaded version."
			}
			opened = append(opened, parsed.Opened)
		}
		result["opened"] = opened
		return result, nil
	})
}
