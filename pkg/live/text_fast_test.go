package live

import (
	"errors"
	"fmt"
	"html"
	"io"
	"strings"
	"testing"
)

type formattedText string

func (formattedText) String() string { return "<named&>" }

func TestRenderTextParity(t *testing.T) {
	for i := 0; i < 256; i++ {
		s := "prefix" + string([]byte{byte(i)}) + "suffix"
		var d document
		if err := WriteText(&d, s); err != nil || d.String() != html.EscapeString(s) {
			t.Fatalf("document escaping %q: got %q, err %v", s, d.String(), err)
		}
		if got, want := RenderText(s), html.EscapeString(s); got != want {
			t.Fatalf("%q: got %q want %q", s, got, want)
		}
	}
	for _, v := range []any{nil, formattedText("ignored"), 123, true, "複合<&>'\""} {
		if got, want := RenderText(v), html.EscapeString(fmt.Sprint(v)); got != want {
			t.Errorf("%T: got %q want %q", v, got, want)
		}
	}
}

type failingSink struct{}

func (failingSink) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestFragmentDestinations(t *testing.T) {
	var d document
	var b strings.Builder
	for _, w := range []io.Writer{&d, &b} {
		if err := WriteString(w, "π<"); err != nil {
			t.Fatal(err)
		}
	}
	if d.String() != "π<" || b.String() != d.String() {
		t.Fatal("writer mismatch")
	}
	if err := WriteString(failingSink{}, "x"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestWriteTextParity(t *testing.T) {
	var d document
	var b strings.Builder
	for _, v := range []any{nil, formattedText("ignored"), 123, true, "複合<&>'\"", "", strings.Repeat("<a&", 1024)} {
		want := html.EscapeString(fmt.Sprint(v))
		d.Reset()
		b.Reset()
		for _, w := range []io.Writer{&d, &b} {
			if err := WriteText(w, v); err != nil {
				t.Fatal(err)
			}
		}
		if d.String() != want || b.String() != want {
			t.Errorf("%T: escaped output mismatch", v)
		}
	}
	if err := WriteText(failingSink{}, ""); err != io.ErrClosedPipe {
		t.Fatal(err)
	}
}
