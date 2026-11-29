// Package script provides GScript syntax highlighting and formatting.
package script

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/oligo/gvcode/textstyle/syntax"
)

var keywords = words("class extends implements import instanceof interface native package volatile throws break case continue default do else elseif for function if in return switch while with xor public const enum")

var memoryWords = words("new datablock")

var builtinWords = words("true false nil null pi")

var extraWords = words("this thiso temp server serverr client clientr player")

var numberRules = []struct {
	pattern *regexp.Regexp
	scope   syntax.StyleScope
}{
	{regexp.MustCompile(`^0[xX][0-9a-fA-F]+[Ll]?\b`), "number"},
	{regexp.MustCompile(`^[0-9]*\.[0-9]+([eE][-+]?[0-9]+)?[fFdD]?\b`), "number.float"},
	{regexp.MustCompile(`^[0-9]+[eE][-+]?[0-9]+[fFdD]?\b`), "number.float"},
	{regexp.MustCompile(`^[0-9]+[fFdD]\b`), "number.float"},
	{regexp.MustCompile(`^[0-9]+[Ll]?\b`), "number"},
}

func words(list string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(list) {
		set[word] = true
	}
	return set
}

func isWordByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// Highlight returns syntax tokens for GScript source, matching the Suite editor grammar.
func Highlight(src string) []syntax.Token {
	tokens := make([]syntax.Token, 0, len(src)/6)
	done, runes := 0, 0
	runeAt := func(off int) int {
		runes += utf8.RuneCountInString(src[done:off])
		done = off
		return runes
	}
	emit := func(start, end int, scope syntax.StyleScope) {
		tokens = append(tokens, syntax.Token{Start: runeAt(start), End: runeAt(end), Scope: scope})
	}
	until := func(from int, stop string) int {
		if at := strings.Index(src[from:], stop); at >= 0 {
			return from + at + len(stop)
		}
		return len(src)
	}
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case strings.HasPrefix(src[i:], "//"):
			end := len(src)
			if at := strings.IndexByte(src[i:], '\n'); at >= 0 {
				end = i + at
			}
			emit(i, end, "comment")
			i = end
		case strings.HasPrefix(src[i:], "/*"):
			end := until(i+2, "*/")
			emit(i, end, "comment")
			i = end
		case c == '"' || c == '\'':
			end := until(i+1, string(c))
			emit(i, end, "string")
			i = end
		case c >= '0' && c <= '9' || c == '.' && i+1 < len(src) && src[i+1] >= '0' && src[i+1] <= '9':
			end := i + 1
			for _, rule := range numberRules {
				if n := len(rule.pattern.FindString(src[i:])); n > 0 {
					end = i + n
					emit(i, end, rule.scope)
					break
				}
			}
			i = end
		case isWordByte(c):
			end := i + 1
			for end < len(src) && isWordByte(src[end]) {
				end++
			}
			word, next := src[i:end], end
			for next < len(src) && (src[next] == ' ' || src[next] == '\t') {
				next++
			}
			bounded := i == 0 || !isWordByte(src[i-1])
			var scope syntax.StyleScope
			switch {
			case bounded && builtinWords[word]:
				scope = "keyword.builtin"
			case bounded && extraWords[word]:
				scope = "keyword.extras"
			case keywords[word]:
				scope = "keyword"
			case memoryWords[word]:
				scope = "keyword.memory"
			case next < len(src) && src[next] == '(':
				scope = "function.call"
			case word == "name":
				scope = "variable.property"
			}
			if scope != "" {
				emit(i, end, scope)
			}
			i = end
		case strings.IndexByte("-~^@/%|=+*!?&<>[]", c) >= 0:
			emit(i, i+1, "operator")
			i++
		case strings.IndexByte("{}();:,.", c) >= 0:
			emit(i, i+1, "delimiter")
			i++
		default:
			_, size := utf8.DecodeRuneInString(src[i:])
			i += size
		}
	}
	return tokens
}
