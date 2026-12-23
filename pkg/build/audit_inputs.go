package build

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Stage authored inputs for tools that inspect a project as a route tree.
// Normal builds need only the route tree and compile Go packages in place.
func stageAuditInputs(ctx context.Context, root, tmp string) error {
	for _, name := range []string{"pkg", "internal", "alela/external"} {
		dir := filepath.Join(root, name)
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if path == dir && os.IsNotExist(err) {
					return nil
				}
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if d.IsDir() {
				switch d.Name() {
				case "target", "node_modules", ".out", ".tools", ".git":
					return fs.SkipDir
				}
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("linked audit input %s", path)
			}
			if !d.Type().IsRegular() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if name != "alela/external" && ext != ".go" {
				return nil
			}
			if name == "alela/external" {
				switch ext {
				case ".go", ".js", ".ts", ".mjs", ".cjs", ".rs", ".c", ".h", ".cpp", ".zig", ".toml", ".json", ".sh":
				default:
					if d.Name() != "Makefile" {
						return nil
					}
				}
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return write(filepath.Join(tmp, rel), data)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
