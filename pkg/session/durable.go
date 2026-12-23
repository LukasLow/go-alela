package session

import (
	"errors"
	"fmt"
	"net/http"
	"os"
)

type diskStore struct {
	root     *os.Root
	dir      *os.File
	lock     *os.File
	name     string
	identity os.FileInfo
}

// ProvisionDisk exclusively creates an empty database. The path must be
// absolute inside an existing private directory, on macOS or Linux.
func ProvisionDisk(path string, options Options) error {
	m, err := New(options)
	if err != nil {
		return err
	}
	disk, err := openDiskDir(path)
	if err != nil {
		return err
	}
	defer disk.close()
	return disk.store(m.options, m.state, true)
}

// OpenDisk opens a provisioned, process-exclusive durable session manager.
func OpenDisk(path string, options Options) (*Manager, error) {
	m, err := New(options)
	if err != nil {
		return nil, err
	}
	disk, err := openDiskDir(path)
	if err != nil {
		return nil, err
	}
	rows, err := disk.load(m.options, m.now())
	if err != nil {
		disk.close()
		return nil, err
	}
	m.disk, m.state = disk, rows
	return m, nil
}

// Close releases a durable manager's exclusive lock. Closed durable managers
// reject new requests and writes. Close is a no-op on an in-memory manager.
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.disk == nil || m.disk.lock == nil {
		return nil
	}
	m.fault = errors.New("session: durable manager closed")
	return m.disk.close()
}

func (m *Manager) publish(state map[sessionKey]record) error {
	if m.disk != nil {
		if err := m.disk.store(m.options, state, false); err != nil {
			m.fault = fmt.Errorf("session: durable store unavailable: %w", err)
			return m.fault
		}
	}
	m.state = state
	return nil
}

func (m *Manager) failed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.fault != nil
}

func unavailable(w http.ResponseWriter) {
	clear(w.Header())
	w.Header().Set("Cache-Control", "no-store")
	http.Error(w, "Session service unavailable.", http.StatusServiceUnavailable)
}

type durableResponse struct {
	http.ResponseWriter
	manager   *Manager
	committed bool
	failed    bool
}

func (w *durableResponse) WriteHeader(status int) {
	if w.committed {
		return
	}
	w.committed = status >= 200 || status == http.StatusSwitchingProtocols
	if w.manager.failed() {
		w.committed, w.failed = true, true
		unavailable(w.ResponseWriter)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.ResponseWriter.WriteHeader(status)
}

func (w *durableResponse) Write(data []byte) (int, error) {
	if !w.committed {
		if len(data) > 0 && w.Header().Get("Content-Type") == "" && w.Header().Get("Content-Encoding") == "" {
			w.Header().Set("Content-Type", http.DetectContentType(data))
		}
		w.WriteHeader(http.StatusOK)
	}
	if w.failed {
		return 0, errors.New("session: durable response unavailable")
	}
	return w.ResponseWriter.Write(data)
}

func (w *durableResponse) FlushError() error {
	w.WriteHeader(http.StatusOK)
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *durableResponse) Flush() { _ = w.FlushError() }

func (w *durableResponse) Unwrap() http.ResponseWriter { return w.ResponseWriter }
