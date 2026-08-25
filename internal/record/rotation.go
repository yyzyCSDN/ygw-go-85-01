package record

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/cespare/xxhash/v2"
)

func RollingChecksum(previous uint64, line string) uint64 {
	digest := xxhash.New()
	digest.WriteString(fmt.Sprintf("%016x", previous))
	digest.WriteString(line)
	return digest.Sum64()
}

type RotationPolicy struct {
	Limit      int64
	KeepFiles  int
	TimeFormat string
}

func DefaultRotationPolicy() RotationPolicy {
	return RotationPolicy{
		Limit:      4096,
		KeepFiles:  7,
		TimeFormat: "20060102-150405",
	}
}

func (p RotationPolicy) Normalize() RotationPolicy {
	if p.Limit <= 0 {
		p.Limit = 4096
	}
	if p.KeepFiles <= 0 {
		p.KeepFiles = 7
	}
	if p.TimeFormat == "" {
		p.TimeFormat = "20060102-150405"
	}
	return p
}

func (p RotationPolicy) ArchiveName(base string, at time.Time) string {
	sum := xxhash.Sum64String(base + at.UTC().Format(p.TimeFormat))
	return fmt.Sprintf("%s.%s.%016x", base, at.UTC().Format(p.TimeFormat), sum)
}


func flushAndClose(handle *os.File, buf *bufio.Writer) error {
	if err := flushBuffer(buf); err != nil {
		return err
	}
	return handle.Close()
}

func flushBuffer(buf *bufio.Writer) error {
	if buf == nil {
		return nil
	}
	return buf.Flush()
}
