package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestOfflineDocs(t *testing.T) {
	t.Chdir(t.TempDir())
	var index bytes.Buffer
	if err := writeDocs(&index, nil); err != nil {
		t.Fatal(err)
	}
	entries, err := manual.ReadDir("docs")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		topic := strings.TrimSuffix(entry.Name(), ".md")
		var page bytes.Buffer
		if err := writeDocs(&page, []string{topic}); err != nil {
			t.Fatal(err)
		}
		prefix := "# "
		if topic == "skill" {
			prefix = "---\nname: alela\n"
		}
		if !strings.HasPrefix(page.String(), prefix) || !strings.Contains(index.String(), "  "+topic+" ") {
			t.Fatalf("missing page or index entry for %s", topic)
		}
	}
	for _, args := range [][]string{{"../go.mod"}, {"unknown"}, {"routes", "extra"}} {
		if writeDocs(os.Stdout, args) == nil {
			t.Errorf("accepted %q", args)
		}
	}
}
