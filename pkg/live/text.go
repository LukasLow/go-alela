package live

import (
	"fmt"
	"html"
	"io"
)

// Text formats arbitrary values using fmt.Sprint and escapes them for HTML.
func Text(value any) string { return RenderText(value) }

var htmlSpecial = [256]bool{'&': true, '<': true, '>': true, '"': true, 39: true}

// RenderText avoids boxing strings at generated call sites. Named types
// retain their Formatter and Stringer behavior through the fallback.
func RenderText[T any](value T) string {
	s, ok := any(value).(string)
	if !ok {
		s = fmt.Sprint(value)
	}
	for i := 0; i < len(s); i++ {
		if htmlSpecial[s[i]] {
			return html.EscapeString(s)
		}
	}
	return s
}

// WriteString writes one generated fragment. The page buffer already supports
// string writes. Keep io.WriteString semantics for arbitrary user writers.
func WriteString(w io.Writer, text string) error {
	if d, ok := w.(*document); ok {
		_, err := d.Buffer.WriteString(text)
		return err
	}
	_, err := io.WriteString(w, text)
	return err
}
