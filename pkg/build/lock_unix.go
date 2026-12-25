//go:build darwin || linux || freebsd || netbsd || openbsd || dragonfly

package build

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// Lock the project directory so a crash releases the lock and strict checks
// need no writable file. Each contender uses an independent file description.
func lockProject(root string) (func(), error) {
	dir, err := os.Open(root)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(dir.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		dir.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("%w in %s", ErrBundleInProgress, root)
		}
		return nil, fmt.Errorf("lock project %s: %w", root, err)
	}
	return func() { dir.Close() }, nil
}
