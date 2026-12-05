package sink

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Sink is a destination for result lines.
type Sink interface {
	Write(string) error
	Close() error
}

// Echo writes to an io.Writer (stdout), mutex-guarded.
type Echo struct {
	mu sync.Mutex
	w  io.Writer
}

func NewEcho(w io.Writer) *Echo { return &Echo{w: w} }

func (e *Echo) Write(s string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	_, err := io.WriteString(e.w, s)
	return err
}

func (e *Echo) Close() error { return nil }

const rotateBytes = 100 * 1024 * 1024

// File appends to result.txt and rotates at ~100MB of written data.
type File struct {
	mu      sync.Mutex
	f       *os.File
	dir     string
	path    string
	written int64
}

func NewFile(dir string) (*File, error) {
	f := &File{dir: dir, path: filepath.Join(dir, "result.txt")}
	var err error
	f.f, err = os.OpenFile(f.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (f *File) Write(s string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	n, err := io.WriteString(f.f, s)
	f.written += int64(n)
	if err != nil {
		return err
	}
	if f.written >= rotateBytes {
		return f.rotateLocked()
	}
	return nil
}

func (f *File) rotateLocked() error {
	if err := f.f.Close(); err != nil {
		return err
	}
	rotated := filepath.Join(f.dir, fmt.Sprintf("result_%d.txt", time.Now().Unix()))
	if err := os.Rename(f.path, rotated); err != nil {
		return err
	}
	var err error
	f.f, err = os.OpenFile(f.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	f.written = 0
	return nil
}

func (f *File) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.f.Close()
}

// Multi fans writes out to every sink.
type Multi struct {
	sinks []Sink
}

func (m *Multi) Add(s Sink) { m.sinks = append(m.sinks, s) }

func (m *Multi) Write(s string) error {
	for _, sk := range m.sinks {
		if err := sk.Write(s); err != nil {
			return err
		}
	}
	return nil
}

func (m *Multi) Close() error {
	var first error
	for _, sk := range m.sinks {
		if err := sk.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}
