package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStrictCheckRejectsInvalidInput(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "routes")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "+page.alela"), []byte(`<main><a href="/missing">Broken</a></main>`), 0600); err != nil {
		t.Fatal(err)
	}
	err := run(context.Background(), []string{"check", "--strict", root})
	if err == nil || !strings.Contains(err.Error(), "strict check found 3 release issues") {
		t.Fatalf("unexpected strict check result: %v", err)
	}
}

func TestSecretFlagRequiresStrictCheck(t *testing.T) {
	err := run(context.Background(), []string{"check", "--secret-env", "ALELA_SECRET"})
	if err == nil || !strings.Contains(err.Error(), "--strict") {
		t.Fatalf("unexpected secret flag result: %v", err)
	}
}
