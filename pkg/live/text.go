package live

import (
	"fmt"
	"html"
	"io"
)

// Text formats arbitrary values using fmt.Sprint and escapes them for HTML.
func Text(value any) string { return RenderText(value) }

// Keep the fast byte lookup and replacement strings in sync with html.EscapeString.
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

// WriteText writes a single escaped interpolation. Keep one write even for
// empty text on external writers, which can observe boundaries and fail.
func WriteText[T any](w io.Writer, value T) error {
	s, ok := any(value).(string)
	if !ok {
		s = fmt.Sprint(value)
	}
	if d, ok := w.(*document); ok {
		for i := 0; i < len(s); i++ {
			if htmlSpecial[s[i]] {
				d.writeEscaped(s, i)
				return nil
			}
		}
		_, err := d.Buffer.WriteString(s)
		return err
	}
	_, err := io.WriteString(w, RenderText(s))
	return err
}

// Match html.EscapeString byte for byte, including malformed UTF-8.
var htmlEntity = [256]string{'&': "&amp;", '<': "&lt;", '>': "&gt;", '"': "&#34;", 39: "&#39;"}

func (d *document) writeEscaped(s string, first int) {
	dst := d.AvailableBuffer()
	start := 0
	for i := first; i < len(s); i++ {
		if replacement := htmlEntity[s[i]]; replacement != "" {
			if start < i {
				dst = append(dst, s[start:i]...)
			}
			dst = append(dst, replacement...)
			start = i + 1
		}
	}
	dst = append(dst, s[start:]...)
	d.Write(dst)
}
