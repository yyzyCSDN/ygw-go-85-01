package alarm

import (
	"errors"
	"testing"
)

func TestRestoreWritebackErrorNotSwallowed(t *testing.T) {
	manager := NewManager(func(stationID string, recovered bool) error {
		return errors.New("writeback failed")
	})
	manager.Raise("s1", "overflow")
	if err := manager.Recover("s1"); err == nil {
		t.Fatal("writeback failure should return an error")
	}
}
