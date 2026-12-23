package live

import (
	"fmt"
	"html"
)

// Text formats arbitrary values using fmt.Sprint and escapes them for HTML.
func Text(value any) string { return RenderText(value) }

// RenderText avoids boxing strings at generated call sites. Named types
// retain their Formatter and Stringer behavior through the fallback.
func RenderText[T any](value T) string {
	s, ok := any(value).(string)
	if !ok {
		s = fmt.Sprint(value)
	}
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&', '<', '>', '"', '\'':
			return html.EscapeString(s)
		}
	}
	return s
}
