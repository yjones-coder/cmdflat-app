package flatten

import (
	"strings"
	"unicode/utf8"
)

// cleanPaste repairs a copy from a TUI before the shell join.
// A heredoc body is cleaned here with the rest of the paste. The joiner
// then copies that body through unchanged.
func cleanPaste(src string) string {
	src = normalizeNewlines(src)
	src = stripInvisibles(src)
	src = stripANSI(src)
	src = mapUnicodeSpaces(src)
	src = mapCurlyQuotes(src)
	src = pullBackslashToNewline(src)
	src = stripFence(src)
	src = stripSharedPrefix(src)
	src = stripPrompts(src)
	src = stripWrapper(src)
	src = dedent(src)
	src = mapFlagDashes(src)
	return src
}

func normalizeNewlines(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	for i := 0; i < len(src); {
		r, size := utf8.DecodeRuneInString(src[i:])
		switch r {
		case '\r':
			if i+size < len(src) && src[i+size] == '\n' {
				b.WriteByte('\n')
				i += size + 1
				continue
			}
			b.WriteByte('\n')
		case '\n', '\u2028', '\u2029', '\u0085':
			b.WriteByte('\n')
		default:
			b.WriteRune(r)
		}
		i += size
	}
	return b.String()
}

func stripInvisibles(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	for _, r := range src {
		if isInvisible(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isInvisible(r rune) bool {
	switch r {
	case '\uFEFF', '\u200B', '\u2060', '\u00AD',
		'\u200E', '\u200F',
		'\u202A', '\u202B', '\u202C', '\u202D', '\u202E',
		'\u2066', '\u2067', '\u2068', '\u2069':
		return true
	default:
		return false
	}
}

func stripANSI(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	for i := 0; i < len(src); {
		if src[i] != 0x1b {
			b.WriteByte(src[i])
			i++
			continue
		}
		if i+1 >= len(src) {
			i++
			continue
		}
		switch src[i+1] {
		case '[':
			j := i + 2
			for j < len(src) && src[j] != '\n' {
				c := src[j]
				j++
				if c >= 0x40 && c <= 0x7e {
					break
				}
			}
			i = j
		case ']':
			j := i + 2
			for j < len(src) && src[j] != '\n' {
				if src[j] == 0x07 {
					j++
					break
				}
				if src[j] == 0x1b && j+1 < len(src) && src[j+1] == '\\' {
					j += 2
					break
				}
				j++
			}
			i = j
		default:
			b.WriteByte(src[i])
			i++
		}
	}
	return b.String()
}

func mapUnicodeSpaces(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	for _, r := range src {
		if isUnicodeSpace(r) {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isUnicodeSpace(r rune) bool {
	switch r {
	case '\u00A0', '\u1680', '\u202F', '\u205F', '\u3000':
		return true
	default:
		return r >= '\u2000' && r <= '\u200A'
	}
}

func mapCurlyQuotes(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	for _, r := range src {
		switch r {
		case '\u2018', '\u2019', '\u201A', '\u201B':
			b.WriteByte('\'')
		case '\u201C', '\u201D', '\u201E', '\u201F':
			b.WriteByte('"')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// An odd run of backslashes, then spaces or tabs, then a newline, is a
// wrapped continuation. Delete the padding so the backslash sits on the newline.
func pullBackslashToNewline(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	for i := 0; i < len(src); {
		if src[i] != '\\' {
			b.WriteByte(src[i])
			i++
			continue
		}
		j := i
		for j < len(src) && src[j] == '\\' {
			j++
		}
		n := j - i
		k := j
		for k < len(src) && (src[k] == ' ' || src[k] == '\t') {
			k++
		}
		if n%2 == 1 && k > j && k < len(src) && src[k] == '\n' {
			b.WriteString(strings.Repeat("\\", n))
			b.WriteByte('\n')
			i = k + 1
			continue
		}
		b.WriteString(src[i:j])
		i = j
	}
	return b.String()
}

func stripFence(src string) string {
	trimmed := strings.TrimRight(src, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines) < 3 || !fenceOpen(lines[0]) || strings.TrimSpace(lines[len(lines)-1]) != "```" {
		return src
	}
	return strings.Join(lines[1:len(lines)-1], "\n")
}

func fenceOpen(line string) bool {
	s := strings.TrimSpace(line)
	if !strings.HasPrefix(s, "```") {
		return false
	}
	for _, r := range s[3:] {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '+' {
			continue
		}
		return false
	}
	return true
}

func stripSharedPrefix(src string) string {
	lines := strings.Split(src, "\n")
	if p, ok := sharedLineNumber(lines); ok {
		return joinStripped(lines, p)
	}
	if p, ok := sharedGutter(lines); ok {
		return joinStripped(lines, p)
	}
	if sharedDiff(lines) {
		return joinStripped(lines, func(line string) string {
			if strings.TrimSpace(line) == "" {
				return line
			}
			return strings.TrimPrefix(line, "+ ")
		})
	}
	return src
}

func joinStripped(lines []string, strip func(string) string) string {
	for i, line := range lines {
		lines[i] = strip(line)
	}
	return strings.Join(lines, "\n")
}

func sharedLineNumber(lines []string) (func(string) string, bool) {
	n := 0
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if _, ok := lineNumberPrefix(line); !ok {
			return nil, false
		}
		n++
	}
	if n == 0 {
		return nil, false
	}
	return func(line string) string {
		if strings.TrimSpace(line) == "" {
			return line
		}
		rest, _ := lineNumberPrefix(line)
		return rest
	}, true
}

func lineNumberPrefix(line string) (string, bool) {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	startDigits := i
	for i < len(line) && line[i] >= '0' && line[i] <= '9' {
		i++
	}
	if i == startDigits {
		return "", false
	}
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	if i >= len(line) {
		return "", false
	}
	r, size := utf8.DecodeRuneInString(line[i:])
	if r != '│' && r != '┃' && r != '|' {
		return "", false
	}
	i += size
	if i < len(line) && line[i] == ' ' {
		i++
	}
	return line[i:], true
}

func sharedGutter(lines []string) (func(string) string, bool) {
	var mark rune
	n := 0
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		g, _, ok := gutterPrefix(line)
		if !ok {
			return nil, false
		}
		if n == 0 {
			mark = g
		} else if g != mark {
			return nil, false
		}
		n++
	}
	if n == 0 {
		return nil, false
	}
	return func(line string) string {
		if strings.TrimSpace(line) == "" {
			return line
		}
		_, rest, _ := gutterPrefix(line)
		return rest
	}, true
}

func gutterPrefix(line string) (rune, string, bool) {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	if i >= len(line) {
		return 0, "", false
	}
	r, size := utf8.DecodeRuneInString(line[i:])
	if r != '│' && r != '┃' {
		return 0, "", false
	}
	i += size
	if i < len(line) && line[i] == ' ' {
		i++
	}
	return r, line[i:], true
}

func sharedDiff(lines []string) bool {
	n := 0
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !strings.HasPrefix(line, "+ ") {
			return false
		}
		n++
	}
	return n > 0
}

func stripPrompts(src string) string {
	lines := strings.Split(src, "\n")
	nonEmpty := 0
	hashAll := true
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		nonEmpty++
		if _, ok := stripToken(line, "# "); !ok {
			hashAll = false
		}
	}
	if hashAll && nonEmpty > 1 {
		for i, line := range lines {
			if next, ok := stripToken(line, "# "); ok {
				lines[i] = next
			}
		}
	}

	firstDollar := false
	seen := false
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if _, ok := stripToken(line, "$ "); ok {
			firstDollar = true
		}
		break
	}
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if next, ok := stripToken(line, "$ "); ok {
			lines[i] = next
			continue
		}
		if next, ok := stripToken(line, "❯ "); ok {
			lines[i] = next
			continue
		}
		if next, ok := stripToken(line, "% "); ok {
			lines[i] = next
		}
	}

	var prev string
	open := false
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if seen {
			if _, ok := stripToken(line, "> "); ok && stripPS2(prev, open, firstDollar) {
				lines[i], _ = stripToken(line, "> ")
			}
		}
		prev = lines[i]
		open = quoteUnclosed(accumulate(lines, i))
		seen = true
	}
	return strings.Join(lines, "\n")
}

func accumulate(lines []string, through int) string {
	return strings.Join(lines[:through+1], "\n")
}

func stripToken(line, token string) (string, bool) {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	if !strings.HasPrefix(line[i:], token) {
		return line, false
	}
	return line[:i] + line[i+len(token):], true
}

func stripPS2(prev string, open, firstDollar bool) bool {
	if oddTrailingBackslash(prev) {
		return true
	}
	if !firstDollar {
		return false
	}
	if open {
		return true
	}
	t := strings.TrimRight(prev, " \t")
	return strings.HasSuffix(t, "&&") || strings.HasSuffix(t, "||") || strings.HasSuffix(t, "|") || strings.HasSuffix(t, "&")
}

func oddTrailingBackslash(line string) bool {
	n := 0
	for i := len(line) - 1; i >= 0 && line[i] == '\\'; i-- {
		n++
	}
	return n%2 == 1
}

func quoteUnclosed(s string) bool {
	var q byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if q == 0 {
			if c == '\'' || c == '"' || c == '`' {
				q = c
			}
			continue
		}
		if q != '\'' && c == '\\' && i+1 < len(s) {
			i++
			continue
		}
		if c == q {
			q = 0
		}
	}
	return q != 0
}

func stripWrapper(src string) string {
	lines := strings.Split(src, "\n")
	if len(lines) == 0 {
		return src
	}
	if inner, ok := unwrapBash(lines[0]); ok {
		lines[0] = inner
	} else if bashHeader(lines[0]) && len(lines) > 1 {
		lines = lines[1:]
	}
	for i, line := range lines {
		if inner, ok := unwrapBash(line); ok {
			lines[i] = inner
		}
	}
	return strings.Join(lines, "\n")
}

func bashHeader(line string) bool {
	s := trimBullet(strings.TrimSpace(line))
	return s == "Bash"
}

func unwrapBash(line string) (string, bool) {
	s := trimBullet(strings.TrimSpace(line))
	if !strings.HasPrefix(s, "Bash(") {
		return "", false
	}
	depth := 0
	for i := strings.IndexByte(s, '('); i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				if strings.TrimSpace(s[i+1:]) != "" {
					return "", false
				}
				return s[len("Bash("):i], true
			}
		}
	}
	return "", false
}

func trimBullet(s string) string {
	for _, mark := range []string{"●", "•"} {
		if strings.HasPrefix(s, mark) {
			s = strings.TrimSpace(strings.TrimPrefix(s, mark))
		}
	}
	return s
}

func dedent(src string) string {
	lines := strings.Split(src, "\n")
	prefix := ""
	set := false
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		ws := leadingWS(line)
		if !set {
			prefix = ws
			set = true
			continue
		}
		prefix = commonPrefix(prefix, ws)
	}
	if prefix == "" {
		return src
	}
	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			lines[i] = line[len(prefix):]
		}
	}
	return strings.Join(lines, "\n")
}

func leadingWS(line string) string {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	return line[:i]
}

func commonPrefix(a, b string) string {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return a[:n]
}

func mapFlagDashes(src string) string {
	rs := []rune(src)
	var q rune
	out := make([]rune, 0, len(rs))
	for i, r := range rs {
		if q != 0 {
			if r == q && !quoteEscaped(rs, i, q) {
				q = 0
			}
			out = append(out, r)
			continue
		}
		if r == '\'' || r == '"' || r == '`' {
			q = r
			out = append(out, r)
			continue
		}
		if (r == '\u2212' || r == '\u2013') && runeTokenStart(rs, i) && runeFlagNext(rs, i+1) {
			out = append(out, '-')
			continue
		}
		out = append(out, r)
	}
	return string(out)
}

func quoteEscaped(rs []rune, i int, q rune) bool {
	if q == '\'' || i == 0 {
		return false
	}
	n := 0
	for j := i - 1; j >= 0 && rs[j] == '\\'; j-- {
		n++
	}
	return n%2 == 1
}

func runeTokenStart(rs []rune, i int) bool {
	if i == 0 {
		return true
	}
	prev := rs[i-1]
	return prev == ' ' || prev == '\t' || prev == '\n'
}

func runeFlagNext(rs []rune, i int) bool {
	if i >= len(rs) {
		return false
	}
	r := rs[i]
	if r == '-' {
		return true
	}
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}
