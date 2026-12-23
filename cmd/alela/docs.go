package main

import (
	"embed"
	"fmt"
	"io"
	"strings"
)

//go:embed docs/*.md
var manual embed.FS

func writeDocs(out io.Writer, args []string) error {
	if len(args) > 1 {
		return fmt.Errorf("usage: alela docs [TOPIC]")
	}
	entries, err := manual.ReadDir("docs")
	if err != nil {
		return err
	}
	list := len(args) == 0 || args[0] == "--help" || args[0] == "-h"
	if list {
		if _, err = fmt.Fprintln(out, "Alela · offline manual\nRun alela docs TOPIC to read a page."); err != nil {
			return err
		}
	}
	for _, entry := range entries {
		topic := strings.TrimSuffix(entry.Name(), ".md")
		if !list && args[0] != topic {
			continue
		}
		body, err := manual.ReadFile("docs/" + entry.Name())
		if err != nil {
			return err
		}
		if !list {
			_, err = out.Write(body)
			return err
		}
		title, _, _ := strings.Cut(string(body), "\n")
		if topic == "skill" {
			title = "Agent entry point (SKILL.md)"
		}
		if _, err = fmt.Fprintf(out, "  %-14s %s\n", topic, strings.TrimPrefix(title, "# ")); err != nil {
			return err
		}
	}
	if !list {
		return fmt.Errorf("unknown topic %q, run alela docs for the index", args[0])
	}
	return nil
}
