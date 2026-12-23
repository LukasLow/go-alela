package build

import (
	"bytes"
	"testing"
)

func TestViewCache(t *testing.T) {
	c := new(ViewCache)
	compile := func(src, pkg, name string) []byte {
		code, err := c.compile("view.alela", []byte(src), pkg, name, map[string]bool{})
		if err != nil {
			t.Fatal(err)
		}
		return code
	}
	a := compile("<p>one</p>", "www", "Page")
	b := compile("<p>one</p>", "www", "Page")
	if &a[0] != &b[0] {
		t.Fatal("cache miss on identical input")
	}
	for _, other := range [][]byte{compile("<p>two</p>", "www", "Page"), compile("<p>one</p>", "app", "Page"), compile("<p>one</p>", "www", "Other")} {
		if bytes.Equal(a, other) {
			t.Fatal("stale generated view")
		}
	}
	if len(c.entries) != 3 {
		t.Fatal("content changes should replace the existing entry")
	}
}
