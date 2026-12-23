package compiler

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

func scopeID(file, src string) string {
	sum := sha256.Sum256([]byte(file + "\x00" + src))
	return fmt.Sprintf("data-a-%x", sum[:6])
}

// cssIndex ignores quoted content, comments and nested brackets.
func cssIndex(s, chars string) int {
	level := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' {
			i++
			continue
		}
		if c == '/' && strings.HasPrefix(s[i:], "/*") {
			n := strings.Index(s[i+2:], "*/")
			if n < 0 {
				return -1
			}
			i += n + 3
			continue
		}
		if c == '"' || c == '\'' {
			for i++; i < len(s); i++ {
				if s[i] == '\\' {
					i++
				} else if s[i] == c {
					break
				}
			}
			continue
		}
		if level == 0 && strings.ContainsRune(chars, rune(c)) {
			return i
		}
		switch c {
		case '[', '(', '{':
			level++
		case ']', ')', '}':
			level--
		}
	}
	return -1
}

func scopeCSS(s, scope string) (string, error) {
	var result strings.Builder
	for {
		n := cssIndex(s, "{;}")
		if n < 0 {
			result.WriteString(s)
			return result.String(), nil
		}
		if s[n] == '}' {
			return "", fmt.Errorf("unexpected }")
		}
		if s[n] == ';' {
			result.WriteString(s[:n+1])
			s = s[n+1:]
			continue
		}
		head := s[:n]
		s = s[n+1:]
		n = cssIndex(s, "}")
		if n < 0 {
			return "", fmt.Errorf("missing }")
		}
		body := s[:n]
		s = s[n+1:]
		for strings.HasPrefix(strings.TrimSpace(head), "/*") {
			stop := strings.Index(head, "*/") + 2
			result.WriteString(head[:stop])
			head = head[stop:]
		}
		var err error
		if at := strings.TrimSpace(head); strings.HasPrefix(at, "@") {
			end := strings.IndexAny(at, " \t\r\n\f(/")
			if end >= 0 {
				at = at[:end]
			}
			switch strings.ToLower(at) {
			case "@media", "@supports", "@layer", "@container", "@scope", "@starting-style":
				body, err = scopeCSS(body, scope)
			}
		} else {
			head, err = selectors(head, scope)
		}
		if err != nil {
			return "", err
		}
		result.WriteString(head + "{" + body + "}")
	}
}

func selectors(s, scope string) (string, error) {
	var out strings.Builder
	for len(s) > 0 {
		n := cssIndex(s, " \t\r\n\f>+~,")
		if n == 0 {
			out.WriteByte(s[0])
			s = s[1:]
			continue
		}
		if n < 0 {
			n = len(s)
		}
		part := s[:n]
		s = s[n:]
		if strings.HasPrefix(part, "/*") {
			end := strings.Index(part, "*/") + 2
			if end < 2 {
				return "", fmt.Errorf("unterminated comment")
			}
			out.WriteString(part[:end])
			part = part[end:]
			if part == "" {
				continue
			}
		}
		if strings.HasPrefix(part, ":global(") {
			stop := cssIndex(part[8:], ")")
			if stop < 0 {
				return "", fmt.Errorf("unterminated :global()")
			}
			out.WriteString(part[8:8+stop] + part[9+stop:])
			continue
		}
		i := cssIndex(part, ":")
		if i < 0 {
			i = len(part)
		}
		out.WriteString(part[:i] + scope + part[i:])
	}
	return out.String(), nil
}
