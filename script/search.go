package script

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// TextMatch is one line of a file that holds the text searched for.
type TextMatch struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

const searchMaxFileBytes = 4 << 20

var searchDefaultExtensions = []string{"txt", "nw", "gmap", "gani", "gs", "gs2", "npc", "md"}

// SearchWords returns up to limit lines under dir that hold every word, in any order and ignoring case.
func SearchWords(dir string, words, extensions []string, limit int) ([]TextMatch, error) {
	needles := make([]string, 0, len(words))
	for _, word := range words {
		if word = strings.ToLower(strings.TrimSpace(word)); word != "" {
			needles = append(needles, word)
		}
	}
	if len(needles) == 0 {
		return nil, fmt.Errorf("nothing to search for")
	}
	return searchLines(dir, extensions, limit, func(line string) bool {
		for _, needle := range needles {
			if !strings.Contains(line, needle) {
				return false
			}
		}
		return true
	})
}

func searchLines(dir string, extensions []string, limit int, match func(line string) bool) ([]TextMatch, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%s is not a folder", dir)
	}
	if len(extensions) == 0 {
		extensions = searchDefaultExtensions
	}
	wanted := make(map[string]bool, len(extensions))
	for _, ext := range extensions {
		wanted[strings.ToLower(strings.TrimPrefix(ext, "."))] = true
	}
	if limit <= 0 {
		limit = 50
	}
	matches := make([]TextMatch, 0, limit)
	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if path != root && strings.HasPrefix(entry.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !wanted[strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))] || !entry.Type().IsRegular() {
			return nil
		}
		if info, err := entry.Info(); err != nil || info.Size() > searchMaxFileBytes {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 64<<10), 1<<20)
		for line := 1; scanner.Scan(); line++ {
			text := scanner.Text()
			if !match(strings.ToLower(text)) {
				continue
			}
			if text = strings.TrimSpace(text); len(text) > 240 {
				cut := 240
				for cut > 0 && !utf8.RuneStart(text[cut]) {
					cut--
				}
				text = text[:cut]
			}
			if matches = append(matches, TextMatch{Path: path, Line: line, Text: text}); len(matches) >= limit {
				return filepath.SkipAll
			}
		}
		return nil
	})
	return matches, walkErr
}

// SearchText returns up to limit lines under dir that hold query, ignoring case.
func SearchText(dir, query string, extensions []string, limit int) ([]TextMatch, error) {
	needle := strings.ToLower(query)
	if strings.TrimSpace(needle) == "" {
		return nil, fmt.Errorf("nothing to search for")
	}
	return searchLines(dir, extensions, limit, func(line string) bool { return strings.Contains(line, needle) })
}
