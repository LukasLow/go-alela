package build

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

// Only statically imported modules run a build. Makefiles are trusted project
// code. Only named public outputs enter the embedded filesystem.
func externalAssets(ctx context.Context, base, dest string, imports, built map[string]bool) error {
	names := make([]string, 0, len(imports))
	for id := range imports {
		names = append(names, id)
	}
	slices.Sort(names)
	for _, id := range names {
		if !moduleName.MatchString(id) {
			return fmt.Errorf("invalid external module %q", id)
		}
		dir := filepath.Join(base, "external", id)
		out := filepath.Join(dir, ".out")
		if !built[id] {
			for _, path := range []string{filepath.Dir(dir), dir, filepath.Join(dir, "Makefile")} {
				info, e := os.Lstat(path)
				if e != nil {
					return fmt.Errorf("external %s: %w", id, e)
				}
				if (path == filepath.Join(dir, "Makefile") && !info.Mode().IsRegular()) || (path != filepath.Join(dir, "Makefile") && !info.IsDir()) {
					return fmt.Errorf("invalid external input %s", path)
				}
			}
			cmd := exec.CommandContext(ctx, "make", "wasm")
			cmd.Dir = dir
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("external %s: make wasm: %w", id, err)
			}
			built[id] = true
		}
		info, e := os.Lstat(out)
		if e != nil || !info.IsDir() {
			return fmt.Errorf("external %s: missing or invalid .out directory", id)
		}
		read := func(name string) ([]byte, error) {
			path := filepath.Join(out, name)
			info, e := os.Lstat(path)
			if e != nil {
				return nil, e
			}
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("expected a regular file at %s", path)
			}
			return os.ReadFile(path)
		}
		wasm, err := read(id + ".wasm")
		if err != nil {
			return err
		}
		if !bytes.HasPrefix(wasm, []byte("\x00asm\x01\x00\x00\x00")) {
			return fmt.Errorf("external %s: invalid WebAssembly header", id)
		}
		var compressed bytes.Buffer
		z := gzip.NewWriter(&compressed)
		if _, err = z.Write(wasm); err != nil {
			return err
		}
		if err = z.Close(); err != nil {
			return err
		}
		if err = write(filepath.Join(dest, id+".wasm.gz"), compressed.Bytes()); err != nil {
			return err
		}
		js, err := read(id + ".mjs")
		if os.IsNotExist(err) {
			js = []byte(fmt.Sprintf(`export const url = new URL('./%s.wasm', import.meta.url);
export default async function instantiate(imports = {}) {
  const response = await fetch(url);
  if (!response.ok) throw new Error('WASM fetch failed: ' + response.status);
  return (await WebAssembly.instantiateStreaming(response, imports)).instance.exports;
}
`, id))
		} else if err != nil {
			return err
		}
		if err = write(filepath.Join(dest, id+".mjs"), js); err != nil {
			return err
		}
	}
	return nil
}
