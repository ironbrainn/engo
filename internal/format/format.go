package format

import (
	"strings"
)

func Source(src string) string {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var out []string
	indent := 0
	prevBlank := false

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			if len(out) > 0 && !prevBlank {
				out = append(out, "")
				prevBlank = true
			}
			continue
		}
		prevBlank = false

		lower := normalizeWords(stripComment(line))

		if isDedentBefore(lower) && indent > 0 {
			indent--
		}

		out = append(out, strings.Repeat("    ", indent)+line)

		if isIndentAfter(lower) {
			indent++
		}
	}

	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, "\n") + "\n"
}

func stripComment(line string) string {
	inStr := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '\\' && inStr && i+1 < len(line) {
			i++
			continue
		}
		if ch == '"' {
			inStr = !inStr
			continue
		}
		if ch == '#' && !inStr {
			return strings.TrimSpace(line[:i])
		}
	}
	return line
}

func normalizeWords(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

func hasPrefixPhrase(lower, phrase string) bool {
	if lower == phrase || strings.HasPrefix(lower, phrase+" ") || strings.HasPrefix(lower, phrase+".") {
		return true
	}
	return false
}

func isDedentBefore(lower string) bool {
	for _, p := range []string{
		"end check",
		"end repeat",
		"end each",
		"end define",
		"end try",
		"stop here",
		"otherwise",
		"on error",
	} {
		if hasPrefixPhrase(lower, p) {
			return true
		}
	}
	return false
}

func isIndentAfter(lower string) bool {
	if hasPrefixPhrase(lower, "please") {
		lower = strings.TrimSpace(strings.TrimPrefix(lower, "please"))
	}
	for _, p := range []string{
		"check if",
		"in case that",
		"otherwise check if",
		"otherwise",
		"repeat while",
		"repeat until",
		"for each",
		"define",
		"try",
		"on error",
	} {
		if hasPrefixPhrase(lower, p) {
			return true
		}
	}
	return false
}
