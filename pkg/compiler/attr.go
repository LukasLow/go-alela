package compiler

import (
	"fmt"
	"html"
	"strconv"
	"strings"
)

func (p *compiler) attribute(key string, component bool, tag string) error {
	if !p.take("=") {
		if component {
			p.emit("%q:true,", key)
		} else {
			p.literal(" " + key)
		}
		return nil
	}
	p.space()
	if p.rest() == "" {
		return p.fail("missing attribute value")
	}
	quote := p.src[p.pos]
	if quote == '"' || quote == '\'' {
		p.pos++
	} else {
		quote = 0
	}
	client := strings.HasPrefix(key, "c:")
	var parts []string
	var raw strings.Builder
	dynamic := false
	for {
		start := p.pos
		for p.pos < len(p.src) {
			b := p.src[p.pos]
			if quote != 0 && b == quote || quote == 0 && (strings.ContainsRune(" \r\n\t\f>", rune(b)) || strings.HasPrefix(p.rest(), "/>")) || b == '{' && (!client || quote == 0) {
				break
			}
			p.pos++
		}
		if start < p.pos {
			s := html.UnescapeString(p.src[start:p.pos])
			raw.WriteString(s)
			parts = append(parts, strconv.Quote(s))
		}
		if !p.take("{") {
			break
		}
		expr, err := p.balanced()
		if err != nil {
			return err
		}
		if client {
			raw.WriteString(expr)
			parts = append(parts, strconv.Quote(expr))
		} else {
			if err := p.expression(expr); err != nil {
				return err
			}
			dynamic = true
			parts = append(parts, "("+expr+")")
		}
	}
	if quote != 0 {
		if !p.take(string(quote)) {
			return p.fail("unclosed attribute %q", key)
		}
	} else if len(parts) == 0 {
		return p.fail("missing value for %q", key)
	}
	if !dynamic {
		if !component && tag == "script" && strings.EqualFold(key, "src") && strings.HasPrefix(raw.String(), "/_alela/external/") {
			name := strings.TrimPrefix(raw.String(), "/_alela/external/")
			id, ok := strings.CutSuffix(name, ".mjs")
			if !ok || id == "" || strings.Trim(id, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-") != "" {
				return p.fail("invalid external WASM module %q", name)
			}
			if p.external != nil {
				p.external[id] = true
			}
			p.wasmScript = true
		}
		if strings.EqualFold(key, "src") && raw.String() == "/_alela/wasm.js" {
			p.wasmScript = true
		}
		if component {
			p.emit("%q:%q,", key, raw.String())
		} else {
			p.literal(" " + key + "=\"" + html.EscapeString(raw.String()) + "\"")
		}
		return nil
	}
	if p.web && tag == "script" && !component {
		return p.fail("script attributes must be static")
	}
	if !component && quote == 0 && len(parts) == 1 {
		switch strings.ToLower(key) {
		case "disabled", "checked", "selected", "required", "readonly", "multiple", "hidden", "open", "autofocus", "autoplay", "controls", "loop", "muted", "novalidate", "inert":
			p.emit("if %s {", parts[0])
			p.literal(" " + key)
			p.emit("}")
			return nil
		}
	}
	value := parts[0]
	if len(parts) > 1 || quote != 0 || !component {
		for i, part := range parts {
			if strings.HasPrefix(part, "(") {
				parts[i] = p.use("fmt") + ".Sprint(" + part + ")"
			}
		}
		value = strings.Join(parts, " + ")
	}
	if component {
		p.emit("%q:%s,", key, value)
		return nil
	}
	attr := strings.ToLower(key)
	attr = attr[strings.LastIndexByte(attr, ':')+1:]
	if strings.HasPrefix(attr, "on") {
		return p.fail("dynamic event handler %q is unsafe, use c:on instead", key)
	}
	switch attr {
	case "style", "srcdoc", "srcset", "imagesrcset", "content", "ping", "values", "from", "to", "by", "attributename":
		return p.fail("unsupported dynamic attribute %q", key)
	case "href", "src", "action", "formaction", "poster", "cite", "background", "data", "longdesc", "usemap", "manifest", "codebase", "archive", "classid", "profile", "icon":
		str := p.use("strings")
		value = fmt.Sprintf(`func(v string)string{
 clean := %[1]s.NewReplacer("\t","","\n","","\r","").Replace(v)
 clean = %[1]s.TrimLeftFunc(clean,func(r rune)bool{return r<=32})
 if scheme,_,found := %[1]s.Cut(clean,":"); found && !%[1]s.ContainsAny(scheme,"/?#") {
 switch %[1]s.ToLower(scheme){
 case "http","https","mailto","tel":
 default:return "#ZgotmplZ"
 }
 }
 return v
 }(%[2]s)`, str, value)
	}
	p.literal(" " + key + "=\"")
	p.write(p.use("html") + ".EscapeString(" + value + ")")
	p.literal("\"")
	return nil
}
