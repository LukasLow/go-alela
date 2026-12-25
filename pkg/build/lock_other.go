//go:build !darwin && !linux && !freebsd && !netbsd && !openbsd && !dragonfly

package build

import (
	"fmt"
	"os"
	"path/filepath"
)

// An exclusive directory works on platforms without flock. Never steal
// an existing lock, including one left by a terminated publisher.
func lockProject(root string) (func(), error) {
	path := filepath.Join(root, ".alela-bundle.lock")
	if err := os.Mkdir(path, 0700); err != nil {
		if os.IsExist(err) {
			return nil, fmt.Errorf("bundle in progress in %s (check %s after an interrupted build)", root, path)
		}
		return nil, err
	}
	return func() { os.Remove(path) }, nil
}
