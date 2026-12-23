package live

import (
	"fmt"
	"html"
	"testing"
)

type printable string

func (p printable) String() string { return "<" + string(p) + ">" }

func TestRenderText(t *testing.T) {
	for _, v := range []any{nil, true, 42, 3.14, 'a', []byte{123}, printable("hello"), "A < B & C", "ȧ💡"} {
		want := html.EscapeString(fmt.Sprint(v))
		if got := Text(v); got != want {
			t.Errorf("%T: %q, want %q", v, got, want)
		}
	}
	if got := RenderText(printable("a&b")); got != "&lt;a&amp;b&gt;" {
		t.Fatal(got)
	}
}
func FuzzRenderText(f *testing.F) {
	for _, v := range []string{"", "plain text", "<>&\"'", "\xff\x00", "🦊 €"} {
		f.Add(v)
	}
	f.Fuzz(func(t *testing.T, v string) {
		var d document
		d.WriteString("prefix")
		if err := WriteText(&d, v); err != nil || d.String() != "prefix"+html.EscapeString(v) {
			t.Fatal("document escaping differs from html.EscapeString")
		}
		if RenderText(v) != html.EscapeString(v) {
			t.Fatal("escaping differs from html.EscapeString")
		}
	})
}
