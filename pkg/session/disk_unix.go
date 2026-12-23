//go:build darwin || linux

package session

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

const maxSnapshotBytes = 128 << 20

type diskRecord struct {
	Host, Digest string
	Expires      time.Time
	Values       map[string]string
}

type diskSnapshot struct {
	Version int
	Options Options
	Records []diskRecord
}

func openDiskDir(path string) (*diskStore, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("session: disk path must be absolute")
	}
	directory, name := filepath.Dir(path), filepath.Base(path)
	if name == "" || strings.HasPrefix(name, ".") {
		return nil, errors.New("session: invalid disk filename")
	}
	initial, err := os.Lstat(directory)
	if err != nil {
		return nil, err
	}
	if !privateFile(initial, true) {
		return nil, errors.New("session: disk directory must be owner-only")
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	disk := &diskStore{root: root, name: name}
	if err := disk.open(initial); err != nil {
		disk.close()
		return nil, err
	}
	return disk, nil
}

func (d *diskStore) open(initial os.FileInfo) error {
	dir, err := d.root.Open(".")
	if err != nil {
		return err
	}
	d.dir = dir
	info, err := d.dir.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(info, initial) || !privateFile(info, true) {
		return errors.New("session: disk directory changed")
	}
	name := "." + d.name + ".lock"
	info, err = d.root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		d.lock, err = d.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if errors.Is(err, os.ErrExist) {
			d.lock, _, err = d.openPrivate(name)
		}
	} else if err == nil {
		d.lock, _, err = d.openPrivate(name)
	}
	if err != nil {
		return err
	}
	if err := syscall.Flock(int(d.lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("session: could not lock durable store: %w", err)
	}
	return nil
}

func (d *diskStore) close() error {
	var failures []error
	if d.lock != nil {
		failures = append(failures, d.lock.Close())
		d.lock = nil
	}
	if d.dir != nil {
		failures = append(failures, d.dir.Close())
	}
	if d.root != nil {
		failures = append(failures, d.root.Close())
	}
	return errors.Join(failures...)
}

func privateFile(info os.FileInfo, directory bool) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Geteuid()) || info.Mode().Perm()&0077 != 0 {
		return false
	}
	if directory {
		return info.IsDir()
	}
	return info.Mode().IsRegular() && stat.Nlink == 1
}

func (d *diskStore) openPrivate(name string) (*os.File, os.FileInfo, error) {
	before, err := d.root.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	if !privateFile(before, false) {
		return nil, nil, errors.New("session: unsafe disk file")
	}
	file, err := d.root.Open(name)
	if err != nil {
		return nil, nil, err
	}
	after, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	if !os.SameFile(after, before) || !privateFile(after, false) {
		file.Close()
		return nil, nil, errors.New("session: disk file changed")
	}
	return file, after, nil
}

func (d *diskStore) load(options Options, now time.Time) (map[sessionKey]record, error) {
	file, info, err := d.openPrivate(d.name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	if info.Size() > maxSnapshotBytes {
		return nil, errors.New("session: durable snapshot exceeds byte limit")
	}
	reader := &io.LimitedReader{R: file, N: maxSnapshotBytes + 1}
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	var snapshot diskSnapshot
	if err := decoder.Decode(&snapshot); err != nil {
		return nil, errors.New("session: malformed durable snapshot")
	}
	if err := decoder.Decode(new(any)); err != io.EOF || reader.N <= 0 {
		return nil, errors.New("session: trailing or oversized durable snapshot data")
	}
	if snapshot.Version != 1 || snapshot.Options != options || snapshot.Records == nil ||
		len(snapshot.Records) > options.MaxSessions {
		return nil, errors.New("session: incompatible durable snapshot")
	}
	state := make(map[sessionKey]record, len(snapshot.Records))
	for _, entry := range snapshot.Records {
		if !validDiskRecord(entry, options) {
			return nil, errors.New("session: invalid durable record")
		}
		key := sessionKey{entry.Host, entry.Digest}
		if _, duplicate := state[key]; duplicate {
			return nil, errors.New("session: duplicate durable record")
		}
		state[key] = record{entry.Expires, entry.Values}
	}
	for key, row := range state {
		if !now.Before(row.until) {
			delete(state, key)
		}
	}
	d.identity = info
	return state, nil
}

func validDiskRecord(entry diskRecord, options Options) bool {
	if entry.Host == "" || canonicalHost(entry.Host) != entry.Host || entry.Expires.IsZero() ||
		entry.Values == nil || len(entry.Values) > options.MaxValues || strings.ToLower(entry.Digest) != entry.Digest {
		return false
	}
	digest, err := hex.DecodeString(entry.Digest)
	if err != nil || len(digest) != sha256.Size {
		return false
	}
	for key, value := range entry.Values {
		if key == "" || len(key) > options.MaxKeyBytes || len(value) > options.MaxValueBytes ||
			!utf8.ValidString(key) || !utf8.ValidString(value) {
			return false
		}
	}
	return true
}

func (d *diskStore) store(options Options, rows map[sessionKey]record, create bool) error {
	if !create {
		info, err := d.root.Lstat(d.name)
		if err != nil {
			return err
		}
		if !privateFile(info, false) || !os.SameFile(info, d.identity) {
			return errors.New("session: stored snapshot changed outside manager")
		}
	}
	snapshot := diskSnapshot{Version: 1, Options: options, Records: make([]diskRecord, 0, len(rows))}
	for key, row := range rows {
		snapshot.Records = append(snapshot.Records, diskRecord{key.host, key.id, row.until, row.values})
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	if len(data) > maxSnapshotBytes {
		return errors.New("session: durable snapshot exceeds byte limit")
	}
	name := "." + d.name + "-" + rand.Text() + ".tmp"
	file, err := d.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer d.root.Remove(name)
	defer file.Close()
	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	identity, err := file.Stat()
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if create {
		if err := d.root.Link(name, d.name); err != nil {
			return err
		}
		if err := d.root.Remove(name); err != nil {
			return err
		}
	} else if err := d.root.Rename(name, d.name); err != nil {
		return err
	}
	if err := d.dir.Sync(); err != nil {
		return err
	}
	d.identity = identity
	return nil
}
