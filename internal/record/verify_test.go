package record

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sewagepumpcontrol/internal/model"
)

func TestRecordFlushesBeforeClose(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run.log")
	recorder := NewRecorder(path, 4096)
	for i := 0; i < 5; i++ {
		_ = recorder.Write(model.RecordEvent{StationID: "s1", Kind: "level", Message: "high"})
	}
	_ = recorder.Close()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "\n") < 5 {
		t.Fatalf("expected 5 records flushed, got %d lines", strings.Count(string(data), "\n"))
	}
}
