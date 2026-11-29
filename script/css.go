package script

import (
	"strings"
	"unicode/utf8"

	"github.com/oligo/gvcode/textstyle/syntax"
)

// HighlightCSS returns syntax tokens for a stylesheet.
func HighlightCSS(src string) []syntax.Token {
	tokens := make([]syntax.Token, 0, len(src)/6)
	done, runes, depth, inValue := 0, 0, 0, false
	runeAt := func(off int) int {
		runes += utf8.RuneCountInString(src[done:off])
		done = off
		return runes
	}
	emit := func(start, end int, scope syntax.StyleScope) {
		tokens = append(tokens, syntax.Token{Start: runeAt(start), End: runeAt(end), Scope: scope})
	}
	word := func(c byte) bool {
		return c == '-' || c == '_' || c >= 0x80 || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	selector := func(from int) bool {
		at := strings.IndexAny(src[from:], "{;}")
		return at >= 0 && src[from+at] == '{'
	}
	for i := 0; i < len(src); {
		c, j := src[i], i+1
		switch {
		case strings.HasPrefix(src[i:], "/*"):
			j = len(src)
			if at := strings.Index(src[i+2:], "*/"); at >= 0 {
				j = i + 2 + at + 2
			}
			emit(i, j, "comment")
		case c == '"' || c == '\'':
			for j < len(src) && src[j] != c && src[j] != '\n' {
				if src[j] == '\\' {
					j++
				}
				j++
			}
			j = min(len(src), j+1)
			emit(i, j, "string")
		case c == '{' || c == '}' || c == ';' || c == ':' && (depth > 0 && !selector(i)) || c == ',':
			if c == '{' {
				depth++
			} else if c == '}' {
				depth = max(0, depth-1)
			}
			inValue = c == ':' || c == ',' && inValue
			emit(i, j, "delimiter")
		case inValue && (c == '#' || c >= '0' && c <= '9' || (c == '.' || c == '-') && j < len(src) && (src[j] == '.' || src[j] >= '0' && src[j] <= '9')):
			for j < len(src) && (word(src[j]) || src[j] == '.' || src[j] == '%') {
				j++
			}
			emit(i, j, "number")
		case c == '!' || c == '@':
			for j < len(src) && word(src[j]) {
				j++
			}
			emit(i, j, "keyword")
		case word(c) || (c == '.' || c == '#' || c == '*' || c == ':') && !inValue:
			for j < len(src) && (word(src[j]) || !inValue && src[j] == ':' && selector(j)) {
				j++
			}
			switch {
			case inValue && j < len(src) && src[j] == '(':
				emit(i, j, "function.call")
			case inValue:
				emit(i, j, "keyword.builtin")
			case selector(i):
				emit(i, j, "keyword")
			case depth > 0:
				emit(i, j, "variable.property")
			}
		}
		i = j
	}
	return tokens
}
