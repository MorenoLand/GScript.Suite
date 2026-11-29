package app

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

type lintProblem struct {
	Line, Column int
	Message      string
	Warning      bool
}

func (p lintProblem) String() string {
	return fmt.Sprintf("[line %d:%d] %s", p.Line, p.Column, p.Message)
}

var lintStrings = []struct {
	pattern *regexp.Regexp
	empty   string
}{{regexp.MustCompile(`"(?:[^"\\]|\\.)*"`), `""`}, {regexp.MustCompile(`'(?:[^'\\]|\\.)*'`), `''`}}

var lintHeader = regexp.MustCompile(`(?i)^\s*(if|else\s*if|elseif|while|for|function|switch|case|default|else|do|try|catch|finally)\b`)

// lintScript reports the problems the Suite script editor lists for its Test button.
func lintScript(src string) []lintProblem {
	code := []rune(src)
	var out []lintProblem
	i, line, col := 0, 1, 1
	open := map[rune][][2]int{}
	report := func(line, col int, warning bool, message string) {
		out = append(out, lintProblem{Line: line, Column: col, Message: message, Warning: warning})
	}
	at := func(off int) rune {
		if off < len(code) {
			return code[off]
		}
		return 0
	}
	advance := func() rune {
		c := code[i]
		i++
		if c == '\n' {
			line, col = line+1, 1
		} else {
			col++
		}
		return c
	}
	space := func() {
		for i < len(code) && (code[i] == ' ' || code[i] == '\t' || code[i] == '\r') {
			advance()
		}
	}
	letter := func(c rune) bool { return c <= unicode.MaxASCII && unicode.IsLetter(c) }
	starts := func(c rune) bool { return c == '_' || c == '$' || letter(c) }
	part := func(c rune) bool { return starts(c) || c >= '0' && c <= '9' }
	word := func(match func(rune) bool) string {
		from := i
		for i < len(code) && match(code[i]) {
			advance()
		}
		return string(code[from:i])
	}
	for i < len(code) {
		sl, sc, ch := line, col, code[i]
		switch {
		case ch == '/' && at(i+1) == '*':
			advance()
			advance()
			closed := false
			for i < len(code) && !closed {
				if closed = code[i] == '*' && at(i+1) == '/'; closed {
					advance()
				}
				advance()
			}
			if !closed {
				report(sl, sc, false, "Unclosed block comment")
			}
		case ch == '/' && at(i+1) == '/':
			word(func(c rune) bool { return c != '\n' })
		case ch == '"' || ch == '\'':
			advance()
			closed := false
			for i < len(code) && !closed && code[i] != '\n' {
				if code[i] == '\\' {
					if advance(); i < len(code) {
						advance()
					}
					continue
				}
				closed = advance() == ch
			}
			if !closed {
				report(sl, sc, false, "Unclosed string literal")
			}
		case ch == '{' || ch == '(' || ch == '[':
			open[ch] = append(open[ch], [2]int{sl, sc})
			advance()
		case ch == '}' || ch == ')' || ch == ']':
			key := map[rune]rune{'}': '{', ')': '(', ']': '['}[ch]
			if n := len(open[key]); n > 0 {
				open[key] = open[key][:n-1]
			} else {
				report(sl, sc, false, fmt.Sprintf("Unexpected '%c'", ch))
			}
			advance()
		case starts(ch):
			switch w := word(part); w {
			case "if", "while", "for":
				if space(); at(i) != '(' {
					report(sl, sc, false, fmt.Sprintf("'%s' missing '('", w))
				}
			case "function":
				if space(); starts(at(i)) {
					word(part)
					space()
				}
				if at(i) != '(' {
					report(sl, sc, false, "'function' missing '('")
				}
			case "else":
				if space(); letter(at(i)) {
					from := i
					if next := word(letter); next != "if" && at(i) != '{' && at(i) != '\n' {
						i = from
					}
				} else if i < len(code) && !slices.Contains([]rune{'{', '\n', '/'}, code[i]) {
					report(sl, sc, true, "'else' should be followed by '{' or 'if'")
				}
			}
		default:
			advance()
		}
	}
	for _, key := range []rune{'{', '(', '['} {
		for _, p := range open[key] {
			report(p[0], p[1], false, fmt.Sprintf("Unclosed '%c'", key))
		}
	}
	for n, text := range strings.Split(src, "\n") {
		text, _, _ = strings.Cut(text, "//")
		for _, s := range lintStrings {
			text = s.pattern.ReplaceAllLiteralString(text, s.empty)
		}
		trimmed := strings.TrimSpace(text)
		if trimmed == "" || strings.ContainsAny(trimmed[:1], "{}") || strings.ContainsAny(trimmed[len(trimmed)-1:], `{};,\`) || lintHeader.MatchString(trimmed) {
			continue
		}
		if strings.HasSuffix(trimmed, ")") {
			report(n+1, len([]rune(strings.TrimRightFunc(text, unicode.IsSpace))), true, "Statement possibly missing ';'")
		}
	}
	return out
}
