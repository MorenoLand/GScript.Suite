package script

import (
	"regexp"
	"strings"
)

var (
	reDirective  = regexp.MustCompile(`^//#CLIENTSIDE\s*$`)
	reTrailing   = regexp.MustCompile(`[ \t]+\n`)
	reBreakAfter = regexp.MustCompile(`([{};])`)
	reBlankRun   = regexp.MustCompile(`\n+`)
	reJoinBefore = regexp.MustCompile(`\n([;,\])])`)
	reCloseSemi  = regexp.MustCompile(`([}\]])\n;`)
	reCloseComma = regexp.MustCompile(`([}\]])\n,`)
	reSimple     = regexp.MustCompile(`^[\s"',.:{}\[\]\w-]+$`)
	reSpaceRun   = regexp.MustCompile(`\s+`)
	reArray      = regexp.MustCompile(`=\s*\[\s*([\s\S]*?)\s*\];`)
	reObject     = regexp.MustCompile(`=\s*\{\s*([\s\S]*?)\s*\};`)
	reArgument   = regexp.MustCompile(`\(\s*\{\s*([\s\S]*?)\s*\}\s*\)`)
)

// StripComments removes comments and keeps //#CLIENTSIDE lines.
func StripComments(code string) string {
	lines := strings.Split(code, "\n")
	block := false
	quote := byte(0)
	escaped := false
	for i, line := range lines {
		if !block && reDirective.MatchString(line) {
			continue
		}
		var kept strings.Builder
		for j := 0; j < len(line); j++ {
			ch := line[j]
			pair := line[j:min(j+2, len(line))]
			switch {
			case block:
				if pair == "*/" {
					block, j = false, j+1
				}
				continue
			case quote != 0:
				if ch == '\\' && !escaped {
					escaped = true
				} else {
					if ch == quote && !escaped {
						quote = 0
					}
					escaped = false
				}
			case ch == '"' || ch == '\'' || ch == '`':
				quote = ch
			case pair == "/*":
				block, j = true, j+1
				continue
			case pair == "//":
				j = len(line)
				continue
			}
			kept.WriteByte(ch)
		}
		lines[i] = kept.String()
	}
	return strings.Join(lines, "\n")
}

// StripBlankLines drops empty lines and trailing space.
func StripBlankLines(code string) string {
	var out []string
	for _, line := range strings.Split(code, "\n") {
		if line = strings.TrimRight(line, " \t\r"); strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// Beautify re-indents a script; indent is "2", "4" or "tab".
func Beautify(code, indent string) string {
	unit := map[string]string{"4": "    ", "tab": "\t"}[indent]
	if unit == "" {
		unit = "  "
	}
	code = reTrailing.ReplaceAllString(strings.ReplaceAll(code, "\r\n", "\n"), "\n")
	code = reBlankRun.ReplaceAllString(reBreakAfter.ReplaceAllString(code, "$1\n"), "\n")
	code = reCloseComma.ReplaceAllString(reCloseSemi.ReplaceAllString(reJoinBefore.ReplaceAllString(code, "$1"), "$1;"), "$1,")
	var out []string
	depth := 0
	for _, line := range strings.Split(code, "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		if strings.ContainsRune("}])", rune(line[0])) {
			depth = max(0, depth-1)
		}
		out = append(out, strings.Repeat(unit, depth)+line)
		if strings.ContainsRune("{[(", rune(line[len(line)-1])) {
			depth++
		}
	}
	return compactLiterals(strings.Join(out, "\n"))
}

func compactLiterals(code string) string {
	for _, rule := range []struct {
		re            *regexp.Regexp
		before, after string
		limit         int
	}{{reArray, "= [", "];", 120}, {reObject, "= { ", " };", 120}, {reArgument, "({", "})", 160}} {
		code = rule.re.ReplaceAllStringFunc(code, func(match string) string {
			inner := rule.re.FindStringSubmatch(match)[1]
			if compact := strings.TrimSpace(reSpaceRun.ReplaceAllString(inner, " ")); reSimple.MatchString(inner) && compact != "" && len(compact) <= rule.limit {
				return rule.before + compact + rule.after
			}
			return match
		})
	}
	return code
}
