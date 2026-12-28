package compiler

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (p *compiler) rest() string { return p.src[p.pos:] }
func (p *compiler) take(s string) bool {
	if strings.HasPrefix(p.rest(), s) {
		p.pos += len(s)
		return true
	}
	return false
}
func (p *compiler) space() { p.pos = len(p.src) - len(strings.TrimLeft(p.rest(), " \t\r\n\f")) }
func (p *compiler) name() string {
	start := p.pos
	for _, c := range p.rest() {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && !strings.ContainsRune("-_:.", c) {
			break
		}
		p.pos += utf8.RuneLen(c)
	}
	return p.src[start:p.pos]
}
func (p *compiler) until(end string) (string, error) {
	n := strings.Index(p.rest(), end)
	if n < 0 {
		return "", p.fail("missing %s", end)
	}
	s := p.rest()[:n]
	p.pos += n + len(end)
	return s, nil
}

// balanced skips braces inside quoted strings and comments, including raw Go strings.
func (p *compiler) balanced() (string, error) {
	start := p.pos
	depth := 1
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		p.pos++
		switch c {
		case '\'', '"', '`':
			for p.pos < len(p.src) {
				next := p.src[p.pos]
				p.pos++
				if next == c {
					break
				}
				if next == '\\' && c != '`' && p.pos < len(p.src) {
					p.pos++
				}
			}
		case '/':
			if p.take("*") {
				if _, err := p.until("*/"); err != nil {
					return "", err
				}
			} else if p.take("/") {
				if _, err := p.until("\n"); err != nil {
					return "", err
				}
			}
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return strings.TrimSpace(p.src[start : p.pos-1]), nil
			}
		}
	}
	return "", p.fail("missing }")
}
func (p *compiler) body(end string, depth int) error {
	if depth > 256 {
		return p.fail("template nesting exceeds 256 levels")
	}
	finalElse := false
	for p.pos < len(p.src) {
		start := p.pos
		switch {
		case p.take("<!--"):
			if _, err := p.until("-->"); err != nil {
				return err
			}
			p.literal(p.src[start:p.pos])
		case p.take("<!"):
			if _, err := p.until(">"); err != nil {
				return err
			}
			p.literal(p.src[start:p.pos])
		case p.take("</"):
			name := p.name()
			p.space()
			if end == "@"+name && p.take(">") {
				return nil
			}
			if !strings.EqualFold(end, "/"+name) || !p.take(">") {
				return p.fail("unexpected closing tag </%s>, expected %s", name, end)
			}
			if p.web && strings.EqualFold(name, "head") {
				p.emit("if m,ok:=w.(interface{ AlelaHead() });ok{m.AlelaHead()}")
			}
			p.literal("</" + name + ">")
			return nil
		case p.take("<"):
			if err := p.element(depth, end); err != nil {
				return err
			}
		case p.take("{"):
			s, err := p.balanced()
			if err != nil {
				return err
			}
			switch {
			case strings.HasPrefix(s, "#snippet "):
				name := strings.TrimSpace(s[len("#snippet "):])
				if !strings.HasPrefix(end, "@") || !validName(name) || name == "children" {
					return p.fail("expected a named snippet directly inside a component")
				}
				p.flush()
				saved := p.code
				p.code = p.snippets
				p.emit("%q:func(w %s.Writer)error{", name, p.use("io"))
				if err := p.body("{/snippet}", depth+1); err != nil {
					return err
				}
				p.emit("return nil},")
				p.code = saved
			case s == "/snippet":
				if end != "{/snippet}" {
					return p.fail("unexpected {/snippet}")
				}
				return nil
			case strings.HasPrefix(s, "@render "):
				name := strings.TrimSpace(s[len("@render "):])
				if !validName(name) {
					return p.fail("invalid snippet name")
				}
				p.slot(name)
			case s == "/if" || s == "/each":
				if end != "{"+s+"}" {
					return p.fail("unexpected {%s}", s)
				}
				p.emit("}")
				return nil
			case strings.HasPrefix(s, ":else"):
				if end != "{/if}" || finalElse {
					return p.fail("unexpected {%s}", s)
				}
				if s == ":else" {
					p.emit("} else {")
					finalElse = true
				} else if strings.HasPrefix(s, ":else if ") {
					cond := strings.TrimSpace(s[len(":else if "):])
					if err := p.expression(cond); err != nil {
						return err
					}
					p.emit("} else if (%s) {", cond)
				} else {
					return p.fail("invalid branch {%s}", s)
				}
			case strings.HasPrefix(s, "#if "):
				cond := strings.TrimSpace(s[4:])
				if err := p.expression(cond); err != nil {
					return err
				}
				p.emit("if (%s) {", cond)
				if err := p.body("{/if}", depth+1); err != nil {
					return err
				}
			case strings.HasPrefix(s, "#each "):
				sep := strings.LastIndex(s, " as ")
				if sep < 6 {
					return p.fail("expected {#each items as item, i}")
				}
				expr := strings.TrimSpace(s[6:sep])
				if err := p.expression(expr); err != nil {
					return err
				}
				item, index, hasIndex := strings.Cut(s[sep+4:], ",")
				item = strings.TrimSpace(item)
				index = strings.TrimSpace(index)
				if !validName(item) || hasIndex && (!validName(index) || index == item) {
					return p.fail("invalid each binding")
				}
				if !hasIndex {
					index = "_"
				}
				p.emit("for %s, %s := range (%s) {", index, item, expr)
				p.emit("_ = %s", item)
				if hasIndex {
					p.emit("_ = %s", index)
				}
				if err := p.body("{/each}", depth+1); err != nil {
					return err
				}
			default:
				if err := p.expression(s); err != nil {
					return err
				}
				if p.web {
					live := p.use("github.com/LukasLow/go-alela/pkg/live")
					// Untyped nil cannot supply a generic type argument.
					if strings.Contains(s, "nil") && nilExpression(s) {
						p.write(live + ".Text(" + s + ")")
					} else {
						p.emit("if __alelaErr := %s.WriteText(w, %s); __alelaErr != nil {return __alelaErr}", live, s)
					}
				} else {
					p.write(fmt.Sprintf("%s.EscapeString(%s.Sprint(%s))", p.use("html"), p.use("fmt"), s))
				}
			}
		default:
			n := strings.IndexAny(p.rest(), "<{")
			if n < 0 {
				n = len(p.rest())
			}
			p.literal(p.rest()[:n])
			p.pos += n
		}
	}
	if end != "" {
		return p.fail("missing closing %s", end)
	}
	return nil
}

// IsComponentTag distinguishes renderer calls from markup, including custom
// elements with dotted names. Qualified calls need a Go alias and export.
func IsComponentTag(name string) bool {
	initial, _ := utf8.DecodeRuneInString(name)
	if unicode.IsUpper(initial) {
		return true
	}
	alias, member, dotted := strings.Cut(name, ".")
	first, _ := utf8.DecodeRuneInString(member)
	return dotted && validName(alias) && unicode.IsUpper(first)
}

func (p *compiler) element(depth int, parent string) error {
	name := p.name()
	initial, _ := utf8.DecodeRuneInString(name)
	if !unicode.IsLetter(initial) {
		return p.fail("invalid tag name %q", name)
	}
	alias, member, qualified := strings.Cut(name, ".")
	component := IsComponentTag(name)
	// Aliases are file-scoped, including declarations after the call.
	if qualified && !p.collecting && p.aliases[alias] != "" && !component {
		return p.fail("expected an exported component name in %q", name)
	}
	tag := strings.ToLower(name)
	raw := false
	switch tag {
	case "style", "script", "iframe", "xmp", "noembed", "noscript":
		raw = true
	}
	p.space()
	// SVG use elements with attributes or nested inside svg remain markup.
	// Folder components with client.js have one extra generated scope.
	if name == "use" && (depth == 0 || depth == 1 && parent == "/alela-scope") && p.take(">") {
		block, err := p.until("</use>")
		if err != nil {
			return err
		}
		if p.collecting {
			if p.aliases == nil {
				p.aliases = map[string]string{}
			}
			for _, line := range strings.Split(block, "\n") {
				fields := strings.Fields(line)
				if len(fields) == 0 {
					continue
				}
				if len(fields) != 2 || !validName(fields[0]) || p.aliases[fields[0]] != "" {
					return p.fail("invalid or duplicate library alias in <use>")
				}
				path, err := strconv.Unquote(fields[1])
				if err != nil || path == "" {
					return p.fail("expected quoted module path in <use>")
				}
				p.aliases[fields[0]] = path
			}
		}
		return nil
	}
	if (name == "go" || name == "props") && p.take(">") {
		if depth != 0 {
			return p.fail("<%s> must be top-level", name)
		}
		s, err := p.until("</" + name + ">")
		if err != nil {
			return err
		}
		if name == "go" {
			return p.goBlock(s)
		}
		return p.propsBlock(s)
	}
	if component {
		renderer := name
		module := ""
		if qualified {
			if !validName(alias) || !validName(member) {
				return p.fail("invalid component %q", name)
			}
			renderer = member
			if !p.collecting {
				module = p.aliases[alias]
				if module == "" || p.resolve == nil {
					return p.fail("unresolved component %q (declare a library in <use>)", name)
				}
			}
		}
		if !p.collecting && p.resolve != nil {
			var err error
			renderer, err = p.resolve(module, renderer)
			if err != nil {
				return p.fail("%v", err)
			}
		}
		if !validName(renderer) {
			return p.fail("invalid component %q", name)
		}
		p.emit("if __alelaErr := %s(w,r,map[string]any{", renderer)
	} else if name != "slot" {
		p.literal("<" + name)
	}
	p.wasmScript = false
	seen := map[string]bool{}
	for p.rest() != "" && !strings.HasPrefix(p.rest(), ">") && !strings.HasPrefix(p.rest(), "/>") {
		key := p.name()
		lookup := key
		if !component {
			lookup = strings.ToLower(key)
		}
		if key == "" || seen[lookup] || name == "slot" || component && key == "children" {
			return p.fail("invalid or duplicate attribute %q on <%s>", key, name)
		}
		if p.web && !component && (strings.HasPrefix(strings.ToLower(key), "on") || strings.EqualFold(key, "nonce")) {
			return p.fail("use a registered client action or an external script instead of %q", key)
		}
		seen[lookup] = true
		p.space()
		if err := p.attribute(key, component, tag); err != nil {
			return err
		}
		p.space()
	}
	self := p.take("/>")
	if !self && !p.take(">") {
		return p.fail("unclosed <%s>", name)
	}
	if name == "slot" {
		if !self {
			return p.fail("expected <slot/>")
		}
		p.slot("children")
		return nil
	}
	if component {
		if !self {
			outer := p.snippets
			p.snippets = new(strings.Builder)
			p.emit(`"children":func(w %s.Writer)error{`, p.use("io"))
			if err := p.body("@"+name, depth+1); err != nil {
				return err
			}
			p.emit("return nil},")
			p.code.WriteString(p.snippets.String())
			p.snippets = outer
		}
		p.emit("}); __alelaErr != nil {return __alelaErr}")
		return nil
	}
	if p.scope != "" && tag != "style" && tag != "script" {
		p.literal(" " + p.scope)
	}
	if self {
		if raw {
			return p.fail("raw text tag <%s> requires a closing tag", name)
		}
		p.literal("/>")
		return nil
	}
	if p.web && tag == "script" && p.wasmScript {
		p.emit("if m,ok:=w.(interface{ AlelaWASM() });ok{m.AlelaWASM()}")
	}
	if p.web && (tag == "style" || tag == "script") {
		p.literal(` nonce="`)
		p.write(p.use("github.com/LukasLow/go-alela/pkg/security") + ".Nonce(r)")
		p.literal(`"`)
	}
	p.literal(">")
	switch tag {
	case "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr":
		return nil
	case "style", "script", "iframe", "xmp", "noembed", "noscript":
		s, closeTag, err := p.rawText(tag)
		if err != nil {
			return err
		}
		if tag == "style" {
			if p.scope == "" {
				p.scope = scopeID(p.file, p.src)
			}
			s, err = scopeCSS(s, "["+p.scope+"]")
			if err != nil {
				return p.fail("invalid CSS: %v", err)
			}
		}
		p.literal(s + closeTag)
		return nil
	}
	return p.body("/"+name, depth+1)
}

func (p *compiler) rawText(tag string) (string, string, error) {
	text := p.rest()
	for offset := 0; ; {
		n := strings.Index(text[offset:], "</")
		if n < 0 {
			return "", "", p.fail("missing </%s>", tag)
		}
		n += offset
		offset = n + 2
		tail := text[offset:]
		if len(tail) <= len(tag) || !strings.EqualFold(tail[:len(tag)], tag) {
			continue
		}
		after := tail[len(tag):]
		if !strings.ContainsRune(" \t\r\n\f/>", rune(after[0])) {
			continue
		}
		end := strings.TrimLeft(after, " \t\r\n\f")
		if !strings.HasPrefix(end, ">") {
			return "", "", p.fail("invalid closing tag </%s>", tag)
		}
		stop := len(text) - len(end) + 1
		p.pos += stop
		return text[:n], text[n:stop], nil
	}
}

func (p *compiler) slot(name string) {
	if p.description != nil && !slices.Contains(p.description.Slots, name) {
		p.description.Slots = append(p.description.Slots, name)
	}
	p.emit(`if __alelaSlot, __alelaOK := props[%q].(func(%s.Writer)error); __alelaOK && __alelaSlot != nil {
 if __alelaErr := __alelaSlot(w); __alelaErr != nil {return __alelaErr}
 }`, name, p.use("io"))
}
