//go:build !darwin && !linux

package session

import (
	"errors"
	"time"
)

var errUnsupportedDisk = errors.New("session: durable store is supported on macOS and Linux")

func openDiskDir(string) (*diskStore, error) {
	return nil, errUnsupportedDisk
}

func (*diskStore) close() error { return nil }

func (*diskStore) load(Options, time.Time) (map[sessionKey]record, error) {
	return nil, errUnsupportedDisk
}

func (*diskStore) store(Options, map[sessionKey]record, bool) error {
	return errUnsupportedDisk
}
