package parser

import (
	"errors"
	"strings"
	"unicode"
)

// splitLines splits already-normalized ("\n"-only) text into physical lines,
// dropping the trailing newline and assigning 1-based line numbers.
func splitLines(s string) []physicalLine {
	if s == "" {
		return nil
	}
	s = strings.TrimSuffix(s, "\n")
	raw := strings.Split(s, "\n")
	out := make([]physicalLine, len(raw))
	for i, r := range raw {
		out[i] = physicalLine{num: i + 1, text: r}
	}
	return out
}

func rawTexts(lines []physicalLine) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l.text
	}
	return out
}

// validKey reports whether s is a legal POSIX-style environment variable name.
func validKey(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if r == '_' {
			continue
		}
		if unicode.IsLetter(r) || (i > 0 && unicode.IsDigit(r)) {
			continue
		}
		return false
	}
	return !unicode.IsDigit(rune(s[0]))
}

func indentWidth(s string) int {
	n := 0
	for _, r := range s {
		if r == ' ' {
			n++
		} else if r == '\t' {
			n++
		} else {
			break
		}
	}
	return n
}

func commentBody(trimmed string) string {
	return strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))
}

func firstWord(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

// isInclude reports a line whose first token is the include keyword. A bare
// "include" (or "include?") is also recognised so its empty argument is
// reported as ERR_INVALID_INCLUDE rather than a generic syntax error.
func isInclude(trimmed string) bool {
	if trimmed == "include" || trimmed == "include?" {
		return true
	}
	if !strings.HasPrefix(trimmed, "include") {
		return false
	}
	rest := trimmed[len("include"):]
	if rest == "" {
		return false
	}
	return rest[0] == ' ' || rest[0] == '\t' || rest[0] == '?'
}

// isKeyword reports a line whose first token equals the given directive.
func isKeyword(trimmed, kw string) bool {
	if !strings.HasPrefix(trimmed, kw) {
		return false
	}
	rest := trimmed[len(kw):]
	return rest == "" || rest[0] == ' ' || rest[0] == '\t'
}

// isShellDirective rejects sourcing shorthand that envmerge must never run.
func isShellDirective(trimmed string) bool {
	if isKeyword(trimmed, "source") {
		return true
	}
	return strings.HasPrefix(trimmed, ". ") || trimmed == "."
}

// splitUnquoted separates an unquoted value from a trailing " #comment". A '#'
// with no preceding whitespace belongs to the value (e.g. abc#123).
func splitUnquoted(s string) (value, inline string) {
	s = strings.TrimRight(s, " \t")
	for i := 1; i < len(s); i++ {
		if s[i] == '#' && (s[i-1] == ' ' || s[i-1] == '\t') {
			value = strings.TrimRight(s[:i], " \t")
			inline = commentBody(strings.TrimSpace(s[i:]))
			return value, inline
		}
	}
	return s, ""
}

// extractQuoted scans a quoted region beginning at s[0] (which must be the
// quote char). It returns the quoted text including both quotes and the
// remainder after the closing quote. For double quotes a backslash escapes the
// next character; single quotes have no escaping.
func extractQuoted(quote byte, s string) (quoted, remainder string, ok bool) {
	if len(s) == 0 || s[0] != quote {
		return "", "", false
	}
	for i := 1; i < len(s); i++ {
		if quote == '"' && s[i] == '\\' {
			i++ // skip escaped character
			continue
		}
		if s[i] == quote {
			return s[:i+1], s[i+1:], true
		}
	}
	return "", "", false
}

// parseInline converts text following a closing quote into an inline comment.
func parseInline(remainder string) string {
	trimmed := strings.TrimSpace(remainder)
	if strings.HasPrefix(trimmed, "#") {
		return commentBody(trimmed)
	}
	return ""
}

// splitIncludePath takes the path from an include argument and returns any
// text that follows it. A quoted path may contain spaces; an unquoted path
// ends at the first whitespace. The remainder is returned untrimmed so the
// caller can distinguish an adjacent option from one separated by whitespace.
func splitIncludePath(s string) (path, remainder string, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", "", errors.New("include path is empty")
	}
	if q := s[0]; q == '"' || q == '\'' {
		end := -1
		for i := 1; i < len(s); i++ {
			if s[i] == q {
				end = i
				break
			}
		}
		if end < 0 {
			return "", "", errors.New("unterminated quoted include path")
		}
		path = s[1:end]
		if path == "" {
			return "", "", errors.New("include path is empty")
		}
		return path, s[end+1:], nil
	}
	if end := strings.IndexAny(s, " \t"); end >= 0 {
		return s[:end], s[end:], nil
	}
	return s, "", nil
}
