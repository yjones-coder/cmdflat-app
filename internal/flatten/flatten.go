package flatten

import "strings"

func Flatten(cmd string) (string, error) {
	if strings.TrimSpace(cmd) == "" {
		return "", nil
	}
	cleaned := cleanPaste(cmd)
	if strings.TrimSpace(cleaned) == "" {
		return "", nil
	}
	out, ok := flattenScan(cleaned)
	if !ok {
		return strings.TrimSpace(cmd), nil
	}
	return strings.TrimSpace(out), nil
}

func flattenScan(src string) (string, bool) {
	var out strings.Builder
	pending := false
	tokenStart := true
	awaitHeredoc := false
	stripTabs := false
	delim := ""
	subDepth := 0
	i := 0

	flushSpace := func() {
		if pending && out.Len() > 0 {
			out.WriteByte(' ')
		}
		pending = false
		tokenStart = false
	}

	for i < len(src) {
		if src[i] == '<' && i+2 < len(src) && src[i+1] == '<' && src[i+2] == '<' {
			flushSpace()
			out.WriteString("<<<")
			i += 3
			continue
		}
		if op, word, tabs, next, ok := parseHeredoc(src, i); ok {
			flushSpace()
			out.WriteString(op)
			delim = word
			stripTabs = tabs
			awaitHeredoc = true
			i = next
			continue
		}
		if src[i] == '\'' || src[i] == '"' || src[i] == '`' {
			raw, next := consumeQuoted(src, i)
			flushSpace()
			out.WriteString(renderQuoted(raw, src[i] == '"'))
			i = next
			continue
		}
		if src[i] == '$' && i+1 < len(src) && src[i+1] == '(' {
			flushSpace()
			out.WriteString("$(")
			subDepth++
			i += 2
			continue
		}
		if src[i] == ')' && subDepth > 0 {
			flushSpace()
			out.WriteByte(')')
			subDepth--
			i++
			continue
		}
		if src[i] == '\\' {
			n, at := backslashRun(src, i)
			if at >= 0 {
				if n%2 == 1 {
					if n > 1 {
						flushSpace()
						out.WriteString(strings.Repeat("\\", n-1))
					}
					i = at + 1
					pending = true
					tokenStart = true
					for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
						i++
					}
					continue
				}
				flushSpace()
				out.WriteString(strings.Repeat("\\", n))
				i = at
				continue
			}
		}
		if src[i] == '\n' {
			if awaitHeredoc {
				body, next, found := readHeredoc(src, i+1, delim, stripTabs)
				out.WriteByte('\n')
				out.WriteString(body)
				if !found {
					return "", false
				}
				i = next
				awaitHeredoc = false
				pending = false
				tokenStart = true
				continue
			}
			pending = false
			if subDepth > 0 {
				insert, resume := quoteBreak(out.String(), src, i+1)
				out.WriteString(insert)
				i = resume
				tokenStart = true
				continue
			}
			next := skipBlank(src, i+1)
			if next >= len(src) {
				break
			}
			out.WriteString(separator(out.String(), src, next))
			i = skipIndent(src, next)
			tokenStart = true
			continue
		}
		if src[i] == ' ' || src[i] == '\t' {
			pending = true
			tokenStart = true
			i++
			continue
		}
		if src[i] == '#' && tokenStart {
			for i < len(src) && src[i] != '\n' {
				i++
			}
			pending = false
			continue
		}
		flushSpace()
		out.WriteByte(src[i])
		i++
	}
	if awaitHeredoc {
		return "", false
	}
	return out.String(), true
}

// backslashRun reports how many backslashes start at i, and the index of the
// newline after them. at is -1 when the run is not a line ending.
func backslashRun(src string, i int) (n, at int) {
	j := i
	for j < len(src) && src[j] == '\\' {
		j++
	}
	if j < len(src) && src[j] == '\n' {
		return j - i, j
	}
	return j - i, -1
}

func skipBlank(src string, i int) int {
	for i < len(src) {
		j := i
		for j < len(src) && (src[j] == ' ' || src[j] == '\t') {
			j++
		}
		if j >= len(src) {
			return len(src)
		}
		if src[j] != '\n' {
			return i
		}
		i = j + 1
	}
	return i
}

func skipIndent(src string, i int) int {
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	return i
}

func separator(prev, src string, i int) string {
	j := skipIndent(src, i)
	if j >= len(src) || src[j] == '\n' {
		return ""
	}
	word := peekWord(src, j)
	tok := peekToken(src, j)
	t := strings.TrimRight(prev, " \t")
	if t == "" {
		return ""
	}
	if endsWithPipeline(t) || strings.HasSuffix(t, ";") {
		return " "
	}
	if isJoinKeyword(word) {
		if word == "{" && (strings.HasSuffix(t, ")") || isFunctionDecl(t)) {
			return " "
		}
		if strings.HasSuffix(t, "{") || strings.HasSuffix(t, "(") {
			return " "
		}
		return "; "
	}
	if endsWithOpener(t) || j > i || isFlag(tok) {
		return " "
	}
	return "; "
}

func endsWithPipeline(t string) bool {
	return strings.HasSuffix(t, "&&") || strings.HasSuffix(t, "||") || strings.HasSuffix(t, "|") || strings.HasSuffix(t, "&")
}

func isJoinKeyword(w string) bool {
	switch w {
	case "then", "do", "else", "elif", "fi", "done", "esac", "}":
		return true
	default:
		return false
	}
}

func endsWithOpener(t string) bool {
	if strings.HasSuffix(t, "{") || strings.HasSuffix(t, "(") {
		return true
	}
	switch lastWord(t) {
	case "if", "then", "elif", "else", "do", "while", "until", "for", "case", "in", "select":
		return true
	default:
		return false
	}
}

func isFunctionDecl(t string) bool {
	fields := strings.Fields(t)
	return len(fields) == 2 && fields[0] == "function"
}

func lastWord(t string) string {
	i := len(t)
	for i > 0 {
		c := t[i-1]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			i--
			continue
		}
		break
	}
	return t[i:]
}

func peekWord(src string, i int) string {
	if i >= len(src) {
		return ""
	}
	if src[i] == '{' || src[i] == '}' {
		return src[i : i+1]
	}
	j := i
	for j < len(src) {
		c := src[j]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			j++
			continue
		}
		break
	}
	return src[i:j]
}

func peekToken(src string, i int) string {
	j := i
	for j < len(src) && src[j] != ' ' && src[j] != '\t' && src[j] != '\n' {
		j++
	}
	return src[i:j]
}

func isFlag(tok string) bool {
	if len(tok) < 2 || tok[0] != '-' {
		return false
	}
	if tok[1] == '-' {
		return len(tok) > 2
	}
	c := tok[1]
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func quoteBreak(built, src string, i int) (string, int) {
	j := i
	for {
		k := j
		for k < len(src) && (src[k] == ' ' || src[k] == '\t') {
			k++
		}
		if k < len(src) && src[k] == '\n' {
			j = k + 1
			continue
		}
		break
	}
	k := j
	indent := 0
	for k < len(src) && (src[k] == ' ' || src[k] == '\t') {
		indent++
		k++
	}
	if strings.HasSuffix(built, "-") {
		return "", k
	}
	if indent > 0 && k < len(src) && src[k] != '\n' {
		if strings.HasSuffix(built, " ") {
			return "", k
		}
		return " ", k
	}
	return "\n", i
}

func consumeQuoted(src string, i int) (string, int) {
	q := src[i]
	j := i + 1
	if q == '\'' {
		for j < len(src) && src[j] != '\'' {
			j++
		}
		if j < len(src) {
			j++
		}
		return src[i:j], j
	}
	for j < len(src) {
		if src[j] == '\\' && j+1 < len(src) {
			j += 2
			continue
		}
		if src[j] == q {
			j++
			break
		}
		j++
	}
	return src[i:j], j
}

// renderQuoted keeps a real newline inside quotes. An indented wrap becomes
// one space. A line that ends with "-" is a broken token and is glued.
// Inside double quotes, a backslash immediately before a newline is a
// continuation: both go away, and the spaces that follow stay.
func renderQuoted(seg string, double bool) string {
	var b strings.Builder
	i := 0
	for i < len(seg) {
		if double && seg[i] == '\\' {
			n, at := backslashRun(seg, i)
			if at >= 0 {
				if n%2 == 1 {
					if n > 1 {
						b.WriteString(strings.Repeat("\\", n-1))
					}
					i = at + 1
					continue
				}
				b.WriteString(strings.Repeat("\\", n))
				i = at
			} else {
				b.WriteByte('\\')
				i++
				if i < len(seg) {
					b.WriteByte(seg[i])
					i++
				}
				continue
			}
		}
		if seg[i] == '\n' {
			insert, resume := quoteBreak(b.String(), seg, i+1)
			b.WriteString(insert)
			i = resume
			continue
		}
		b.WriteByte(seg[i])
		i++
	}
	return b.String()
}

func parseHeredoc(src string, i int) (op, word string, tabs bool, next int, ok bool) {
	if i+1 >= len(src) || src[i] != '<' || src[i+1] != '<' {
		return
	}
	if i+2 < len(src) && src[i+2] == '<' {
		return
	}
	j := i + 2
	if j < len(src) && src[j] == '-' {
		tabs = true
		j++
	}
	for j < len(src) && (src[j] == ' ' || src[j] == '\t') {
		j++
	}
	if j >= len(src) {
		return
	}
	if src[j] == '\'' || src[j] == '"' {
		q := src[j]
		j++
		start := j
		for j < len(src) && src[j] != q && src[j] != '\n' {
			j++
		}
		word = src[start:j]
		if j < len(src) && src[j] == q {
			j++
		}
	} else {
		start := j
		for j < len(src) && isHeredocWord(src[j]) {
			j++
		}
		word = src[start:j]
	}
	if word == "" {
		return
	}
	return src[i:j], word, tabs, j, true
}

func isHeredocWord(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\r', '|', '&', ';', '(', ')', '<', '>':
		return false
	default:
		return true
	}
}

func readHeredoc(src string, i int, delim string, stripTabs bool) (string, int, bool) {
	var b strings.Builder
	for i <= len(src) {
		start := i
		for i < len(src) && src[i] != '\n' && src[i] != '\r' {
			i++
		}
		line := src[start:i]
		check := line
		if stripTabs {
			check = strings.TrimLeft(check, "\t")
		}
		closer := check == delim
		b.WriteString(line)
		if i >= len(src) {
			return b.String(), i, closer
		}
		b.WriteByte('\n')
		if src[i] == '\r' {
			i++
		}
		if i < len(src) && src[i] == '\n' {
			i++
		}
		if closer {
			return b.String(), i, true
		}
	}
	return b.String(), i, false
}
