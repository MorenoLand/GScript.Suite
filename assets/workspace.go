package assets

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

const workspaceLimit = 50000

var (
	workspaceMu    sync.Mutex
	workspaceDir   string
	workspaceIndex map[string]string
	workspaceFiles []string
	customImages   = map[string][]byte{}
)

// SetWorkspace chooses the folder whose files resolve by name when the app data has no match.
func SetWorkspace(dir string) {
	workspaceMu.Lock()
	workspaceDir, workspaceIndex, workspaceFiles = dir, nil, nil
	workspaceMu.Unlock()
	forgetImages("")
}

// Workspace is the folder set with SetWorkspace.
func Workspace() string {
	workspaceMu.Lock()
	defer workspaceMu.Unlock()
	return workspaceDir
}

// SetCustomImage makes data resolve under a file name; nil data removes it.
func SetCustomImage(name string, data []byte) {
	workspaceMu.Lock()
	if data == nil {
		delete(customImages, strings.ToLower(name))
	} else {
		customImages[strings.ToLower(name)] = data
	}
	workspaceMu.Unlock()
	forgetImages(name)
}

// FindWorkspaceFile is the path of the workspace file with the base name of name.
func FindWorkspaceFile(name string) (string, bool) {
	workspaceMu.Lock()
	defer workspaceMu.Unlock()
	if workspaceDir == "" {
		return "", false
	}
	if workspaceIndex == nil {
		workspaceIndex = map[string]string{}
		_ = filepath.WalkDir(workspaceDir, func(p string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return nil
			case d.IsDir() && p != workspaceDir && strings.HasPrefix(d.Name(), "."):
				return filepath.SkipDir
			case len(workspaceFiles) >= workspaceLimit:
				return filepath.SkipAll
			case !d.IsDir():
				workspaceFiles = append(workspaceFiles, p)
				if key := strings.ToLower(d.Name()); workspaceIndex[key] == "" {
					workspaceIndex[key] = p
				}
			}
			return nil
		})
	}
	found, ok := workspaceIndex[strings.ToLower(path.Base(filepathSlash(name)))]
	return found, ok
}

func readWorkspace(name string) ([]byte, error) {
	workspaceMu.Lock()
	data, ok := customImages[strings.ToLower(path.Base(name))]
	workspaceMu.Unlock()
	if ok {
		return data, nil
	}
	if found, ok := FindWorkspaceFile(name); ok {
		return os.ReadFile(found)
	}
	return nil, os.ErrNotExist
}

func forgetImages(name string) {
	imgMu.Lock()
	defer imgMu.Unlock()
	clear(imgMissing)
	for key := range imgCache {
		if name != "" && strings.EqualFold(path.Base(key), name) {
			delete(imgCache, key)
		}
	}
}

// WorkspaceFiles lists every file below the workspace folder.
func WorkspaceFiles() []string {
	FindWorkspaceFile("")
	workspaceMu.Lock()
	defer workspaceMu.Unlock()
	return slices.Clone(workspaceFiles)
}

// ForgetImages drops the cached images with a file name so they load again.
func ForgetImages(name string) { forgetImages(name) }
