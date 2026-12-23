package web

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/LukasLow/go-alela/pkg/build"
)

// A plain go run invocation starts with the authored main. Compile the site once,
// then run the same main linked to its generated route tree.
func sourceRun() error {
	_, file, _, ok := runtime.Caller(2)
	if !ok || !filepath.IsAbs(file) {
		return fmt.Errorf("use alela build to produce a standalone server")
	}
	root := filepath.Dir(file)
	dir, err := os.MkdirTemp("", "alela-source-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, "server")
	if err = build.Build(context.Background(), root, bin); err != nil {
		return err
	}
	cmd := exec.Command(bin, os.Args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}
