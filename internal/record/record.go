package record

import (
	"bufio"
	"os"
	"sync"
	"time"

	"sewagepumpcontrol/internal/model"
)

type Recorder struct {
	mu        sync.Mutex
	path      string
	handle    *os.File
	buf       *bufio.Writer
	limit     int64
	written   int64
	openCount int
	checksum  uint64
	now       func() time.Time
}

func NewRecorder(path string, limit int64) *Recorder {
	if limit <= 0 {
		limit = 4096
	}
	return &Recorder{
		path:  path,
		limit: limit,
		now:   time.Now,
	}
}

func (r *Recorder) Write(event model.RecordEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.handle == nil {
		if err := r.openLocked(); err != nil {
			return err
		}
	}
	line := event.Line() + "\n"
	count, err := r.buf.WriteString(line)
	if err != nil {
		return err
	}
	r.written += int64(count)
	r.checksum = RollingChecksum(r.checksum, line)
	if r.written >= r.limit {
		if err := r.rotateLocked(); err != nil {
			return err
		}
	}
	return nil
}

func (r *Recorder) openLocked() error {
	handle, err := os.OpenFile(r.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	r.handle = handle
	r.buf = bufio.NewWriter(handle)
	r.openCount++
	return nil
}

func (r *Recorder) rotateLocked() error {
	if err := r.closeHandleLocked(); err != nil {
		return err
	}
	r.written = 0
	return nil
}

func (r *Recorder) closeHandleLocked() error {
	if r.handle == nil {
		return nil
	}
	if err := r.handle.Close(); err != nil {
		return err
	}
	if r.buf != nil {
		_ = r.buf.Flush()
	}
	r.handle = nil
	r.buf = nil
	r.openCount--
	return nil
}

func (r *Recorder) TrackedHandles() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.openCount
}

func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.handle == nil {
		return nil
	}
	if err := r.handle.Close(); err != nil {
		return err
	}
	if r.buf != nil {
		_ = r.buf.Flush()
	}
	r.handle = nil
	r.buf = nil
	r.openCount--
	return nil
}

func (r *Recorder) Checksum() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.checksum
}
