package build

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const framework = "github.com/LukasLow/go-alela"

// stageModule keeps a project's module path and dependencies. Only the private
// staging copy receives a replacement for the CLI's bundled runtime.
func stageModule(ctx context.Context, root, dir string) (runtimeDir, module string, err error) {
	const minimal = "module " + framework + "\n\ngo 1.25\n"
	input := filepath.Join(root, "go.mod")
	if _, e := os.Lstat(input); os.IsNotExist(e) {
		return dir, framework, write(filepath.Join(dir, "go.mod"), []byte(minimal))
	}
	for _, file := range []string{"go.mod", "go.sum"} {
		path := filepath.Join(root, file)
		info, e := os.Lstat(path)
		if os.IsNotExist(e) && file == "go.sum" {
			continue
		}
		if e != nil {
			return "", "", e
		}
		if !info.Mode().IsRegular() {
			return "", "", fmt.Errorf("%s must be a regular file", file)
		}
		data, e := os.ReadFile(path)
		if e != nil {
			return "", "", e
		}
		if e = write(filepath.Join(dir, file), data); e != nil {
			return "", "", e
		}
	}
	cmd := exec.CommandContext(ctx, "go", "mod", "edit", "-json")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off", "GOTOOLCHAIN=local")
	data, e := cmd.Output()
	if e != nil {
		return "", "", fmt.Errorf("read project go.mod: %w", e)
	}
	var m struct {
		Module  struct{ Path string }
		Replace []struct {
			Old, New struct{ Path, Version string }
		}
	}
	if e = json.Unmarshal(data, &m); e != nil {
		return "", "", e
	}
	if m.Module.Path == "" || m.Module.Path == framework {
		return "", "", fmt.Errorf("choose a distinct application module path")
	}
	args := []string{"mod", "edit"}
	for _, rep := range m.Replace {
		old := rep.Old.Path
		if rep.Old.Version != "" {
			old += "@" + rep.Old.Version
		}
		if rep.Old.Path == framework {
			args = append(args, "-dropreplace="+old)
			continue
		}
		if rep.New.Version == "" && !filepath.IsAbs(rep.New.Path) {
			args = append(args, "-replace="+old+"="+filepath.Join(root, rep.New.Path))
		}
	}
	args = append(args, "-require="+framework+"@v0.0.0", "-replace="+framework+"=./alela_runtime")
	if e = command(ctx, dir, []string{"GOWORK=off", "GOTOOLCHAIN=local"}, args...); e != nil {
		return "", "", e
	}
	runtimeDir = filepath.Join(dir, "alela_runtime")
	if e = write(filepath.Join(runtimeDir, "go.mod"), []byte(minimal)); e != nil {
		return "", "", e
	}
	for _, base := range []string{"pkg", "internal"} {
		e = walk(filepath.Join(root, base), "", func(file string) error {
			if strings.HasSuffix(file, "_test.go") {
				return nil
			}
			rel, e := filepath.Rel(root, file)
			if e != nil {
				return e
			}
			b, e := os.ReadFile(file)
			if e != nil {
				return e
			}
			return write(filepath.Join(dir, rel), b)
		})
		if e != nil {
			return "", "", e
		}
	}
	return runtimeDir, m.Module.Path, nil
}
