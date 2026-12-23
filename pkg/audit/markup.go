package audit

import (
	"html"
	"strconv"
	"strings"
)

type attribute struct {
	value   string
	dynamic bool
	pos     int
}

type element struct {
	name, content   string
	attrs           map[string]attribute
	closing         bool
	pos, contentPos int
}

func (e element) nonempty(name string) bool {
	a, ok := e.attrs[name]
	return ok && (a.dynamic || strings.TrimSpace(a.value) != "")
}

func space(b byte) bool { return strings.ContainsRune(" \t\r\n\f", rune(b)) }

func nameByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' ||
		b >= '0' && b <= '9' || strings.ContainsRune("-_:.@", rune(b))
}

func skipSpace(s string, i int) int {
	for i < len(s) && space(s[i]) {
		i++
	}
	return i
}

func after(s string, i int, marker string) int {
	if n := strings.Index(s[i:], marker); n >= 0 {
		return i + n + len(marker)
	}
	return len(s)
}

func quoted(s string, i int, escapes bool) int {
	q := s[i]
	for i++; i < len(s); i++ {
		if s[i] == q {
			return i + 1
		}
		if escapes && q != '`' && s[i] == '\\' && i+1 < len(s) {
			i++
		}
	}
	return len(s)
}

func expression(s string, i int) int {
	depth := 1
	for i++; i < len(s); {
		switch {
		case s[i] == '\'' || s[i] == '"' || s[i] == '`':
			i = quoted(s, i, true)
		case strings.HasPrefix(s[i:], "//"):
			i = after(s, i, "\n")
		case strings.HasPrefix(s[i:], "/*"):
			i = after(s, i+2, "*/")
		case s[i] == '{':
			i++
			depth++
		case s[i] == '}':
			i++
			depth--
			if depth == 0 {
				return i
			}
		default:
			i++
		}
	}
	return len(s)
}

func markup(s string, template bool) []element {
	var tags []element
	lower := asciiLower(s)
	for i := 0; i < len(s); {
		switch {
		case template && s[i] == '{':
			i = expression(s, i)
		case strings.HasPrefix(s[i:], "<!--"):
			i = after(s, i+4, "-->")
		case strings.HasPrefix(s[i:], "<!") || strings.HasPrefix(s[i:], "<?"):
			i = after(s, i+2, ">")
		case s[i] == '<':
			var tag element
			tag, i = readTag(s, i, template)
			if tag.name == "" {
				continue
			}
			if !tag.closing {
				name := strings.ToLower(tag.name)
				if name == "style" || name == "script" || name == "textarea" ||
					name == "title" || template && (name == "go" || name == "props" || name == "raw") {
					marker := "</" + name + ">"
					if n := strings.Index(lower[i:], marker); n >= 0 {
						tag.content, tag.contentPos = s[i:i+n], i
						i += n + len(marker)
					}
				}
			}
			tags = append(tags, tag)
		default:
			i++
		}
	}
	return tags
}

func asciiLower(s string) string {
	data := []byte(s)
	for i, b := range data {
		if b >= 'A' && b <= 'Z' {
			data[i] += 'a' - 'A'
		}
	}
	return string(data)
}

func readTag(s string, i int, template bool) (element, int) {
	tag := element{pos: i}
	i++
	if i < len(s) && s[i] == '/' {
		tag.closing = true
		i++
	}
	start := i
	for i < len(s) && nameByte(s[i]) {
		i++
	}
	if start == i {
		return tag, i
	}
	tag.name = s[start:i]
	for i = skipSpace(s, i); i < len(s); i = skipSpace(s, i) {
		if s[i] == '>' {
			return tag, i + 1
		}
		if s[i] == '<' {
			return tag, i
		}
		start = i
		for i < len(s) && nameByte(s[i]) {
			i++
		}
		if i == start {
			i++
			continue
		}
		key := strings.ToLower(s[start:i])
		a := attribute{pos: start}
		fromGo := false
		i = skipSpace(s, i)
		if i < len(s) && s[i] == '=' {
			i = skipSpace(s, i+1)
			begin := i
			if i < len(s) {
				switch {
				case s[i] == '"' || s[i] == '\'':
					i = quoted(s, i, false)
					end := i
					if i > begin+1 && s[i-1] == s[begin] {
						end--
					}
					a.value = s[begin+1 : end]
				case template && s[i] == '{':
					a.dynamic, i = true, expression(s, i)
					if i > begin+2 && s[i-1] == '}' {
						expr := strings.TrimSpace(s[begin+1 : i-1])
						if len(expr) > 0 && (expr[0] == '"' || expr[0] == '`') {
							if literal, err := strconv.Unquote(expr); err == nil {
								a.dynamic, a.value, fromGo = false, literal, true
							}
						}
					}
				default:
					for i < len(s) && s[i] != '>' && !space(s[i]) {
						i++
					}
					a.value = s[begin:i]
				}
			}
		}
		if tag.attrs == nil {
			tag.attrs = make(map[string]attribute)
		}
		if _, exists := tag.attrs[key]; !exists {
			if !fromGo {
				a.value = html.UnescapeString(a.value)
			}
			tag.attrs[key] = a
		}
	}
	return tag, i
}

func cssLinks(css string, base int) []attribute {
	var links []attribute
	lower := asciiLower(css)
	for i := 0; i < len(css); {
		switch {
		case strings.HasPrefix(css[i:], "/*"):
			i = after(css, i+2, "*/")
		case css[i] == '"' || css[i] == '\'':
			i = quoted(css, i, true)
		case strings.HasPrefix(lower[i:], "@import"):
			i = skipSpace(css, i+len("@import"))
			if i < len(css) && (css[i] == '"' || css[i] == '\'') {
				var link attribute
				link, i = cssString(css, i, base)
				if link.value != "" {
					links = append(links, link)
				}
			}
		case strings.HasPrefix(lower[i:], "url(") && (i == 0 || !nameByte(css[i-1])):
			i = skipSpace(css, i+len("url("))
			if i == len(css) {
				break
			}
			var link attribute
			if css[i] == '"' || css[i] == '\'' {
				link, i = cssString(css, i, base)
			} else if end := strings.IndexByte(css[i:], ')'); end >= 0 {
				link = attribute{value: strings.TrimSpace(css[i : i+end]), pos: base + i}
				i += end + 1
			} else {
				i = len(css)
			}
			if link.value != "" && !strings.Contains(link.value, "\\") &&
				!strings.Contains(link.value, "/*") {
				links = append(links, link)
			}
		default:
			i++
		}
	}
	return links
}

func cssString(css string, i, base int) (attribute, int) {
	end := quoted(css, i, true)
	if end > i+1 && css[end-1] == css[i] {
		return attribute{value: css[i+1 : end-1], pos: base + i + 1}, end
	}
	return attribute{}, end
}

func srcset(value string) []string {
	var candidates []string
	for i := 0; i < len(value); {
		for i < len(value) && (space(value[i]) || value[i] == ',') {
			i++
		}
		start := i
		if i == len(value) {
			break
		}
		data := strings.HasPrefix(strings.ToLower(value[i:]), "data:")
		for i < len(value) && !space(value[i]) && (data || value[i] != ',') {
			i++
		}
		candidate := value[start:i]
		candidates = append(candidates, strings.TrimRight(candidate, ","))
		if strings.HasSuffix(candidate, ",") {
			continue
		}
		for i < len(value) && value[i] != ',' {
			i++
		}
	}
	return candidates
}
