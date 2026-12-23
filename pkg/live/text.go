package live

import (
	"fmt"
	"html"
	"strings"
)

// Text preserves fmt.Sprint semantics for arbitrary Go expressions. Plain
// strings skip formatting and the HTML replacer when no escaping is needed.
func Text(value any) string {
	s, ok := value.(string)
	if !ok {
		s = fmt.Sprint(value)
	}
	if strings.ContainsAny(s, "&<>\"'") {
		return html.EscapeString(s)
	}
	return s
}
