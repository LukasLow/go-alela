// Run from the repository root with go run .spec/experiments/template-cache.go.
// This isolates template parsing and generation. No files are emitted.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/LukasLow/go-alela/pkg/compiler"
)

type result struct {
	digest [sha256.Size]byte
	output []byte
}

func main() {
	var files []string
	err := filepath.WalkDir("examples", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (strings.HasSuffix(p, ".alela") || strings.HasPrefix(d.Name(), ".")) {
			return fs.SkipDir
		}
		if d.Type().IsRegular() && strings.HasSuffix(p, ".alela") {
			files = append(files, filepath.ToSlash(p))
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	if len(files) == 0 {
		panic("no templates")
	}
	cache := map[string]result{}
	const samples = 31
	modes := []string{"full", "warm", "one miss"}
	times := make([][]time.Duration, len(modes))
	run := func(mode int) [][]byte {
		out := make([][]byte, len(files))
		for i, p := range files {
			src, err := os.ReadFile(p)
			if err != nil {
				panic(err)
			}
			var digest [sha256.Size]byte
			if mode != 0 {
				digest = sha256.Sum256(src)
				if hit, ok := cache[p]; ok && hit.digest == digest && !(mode == 2 && i == len(files)/2) {
					out[i] = hit.output
					continue
				}
			}
			out[i], err = compiler.CompileWeb(p, src, "pages", fmt.Sprintf("View%d", i))
			if err != nil {
				panic(err)
			}
			if mode != 0 {
				cache[p] = result{digest, out[i]}
			}
		}
		return out
	}
	expected := run(1)
	fmt.Printf("%d flat templates, forced miss %s\n", len(files), files[len(files)/2])
	for i := range samples {
		for j := range modes {
			mode := (i + j) % len(modes)
			start := time.Now()
			got := run(mode)
			elapsed := time.Since(start)
			times[mode] = append(times[mode], elapsed)
			for k := range files {
				if !bytes.Equal(expected[k], got[k]) {
					panic("output mismatch: " + files[k])
				}
			}
		}
	}
	for k, mode := range modes {
		slices.Sort(times[k])
		fmt.Printf("%s median %v\n", mode, times[k][samples/2])
	}
}
