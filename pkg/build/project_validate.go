package build

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

// Compile the candidate package against the project's actual Go module before
// replacing its working registry. Hide files that only exist in the old output.
func validateProjectOutput(ctx context.Context, root, stage, dest string) error {
	overlay := struct{ Replace map[string]string }{Replace: map[string]string{
		filepath.Join(root, "alela", "bundle.go"): filepath.Join(stage, "bundle.go"),
	}}
	add := func(dir string, staged bool) error {
		return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if path == dir && !staged && os.IsNotExist(err) {
					return nil
				}
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			backing := ""
			if staged {
				backing = path
			}
			overlay.Replace[filepath.Join(dest, rel)] = backing
			return nil
		})
	}
	if err := add(dest, false); err != nil {
		return err
	}
	if err := add(filepath.Join(stage, "next"), true); err != nil {
		return err
	}
	data, err := json.Marshal(overlay)
	if err != nil {
		return err
	}
	file := filepath.Join(stage, "overlay.json")
	if err := write(file, data); err != nil {
		return err
	}
	args := []string{"build", "-overlay", file, "-o", filepath.Join(stage, "validated.a")}
	if modfile, err := validationModfile(ctx, root, stage); err != nil {
		return err
	} else if modfile != "" {
		args = append(args, "-modfile", modfile)
	}
	cmd := exec.CommandContext(ctx, "go", append(args, "./alela")...)
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("validate generated project: %w\n%s", err, output)
	}
	return nil
}

// Source-only projects can generate packages before adding the framework to
// go.mod. Validate them with the same bundled runtime as standalone generation.
func validationModfile(ctx context.Context, root, stage string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", "mod", "edit", "-json")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GOWORK=off")
	data, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("read project dependencies: %w", err)
	}
	var deps struct {
		Module  struct{ Path string }
		Require []struct{ Path string }
	}
	if err := json.Unmarshal(data, &deps); err != nil {
		return "", err
	}
	if deps.Module.Path == framework {
		return "", nil
	}
	for _, req := range deps.Require {
		if req.Path == framework {
			return "", nil
		}
	}

	runtimeDir := filepath.Join(stage, "runtime")
	if err := write(filepath.Join(runtimeDir, "go.mod"), []byte("module "+framework+"\n\ngo 1.25\n")); err != nil {
		return "", err
	}
	if err := writeRuntime(runtimeDir); err != nil {
		return "", err
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if name == "go.sum" && os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		if err := write(filepath.Join(stage, name), data); err != nil {
			return "", err
		}
	}
	modfile := filepath.Join(stage, "go.mod")
	err = command(ctx, root, []string{"GOWORK=off"}, "mod", "edit", "-modfile", modfile,
		"-require="+framework+"@v0.0.0", "-replace="+framework+"="+runtimeDir)
	return modfile, err
}
