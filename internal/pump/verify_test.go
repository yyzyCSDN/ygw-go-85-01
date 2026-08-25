package pump

import (
	"errors"
	"testing"

	"sewagepumpcontrol/internal/model"
)

func TestBatchStartRollsBackOnFailure(t *testing.T) {
	controller := NewController("s", []string{"p1", "p2"})
	controller.SetStartFn(func(stationID, pumpID string) error {
		if pumpID == "p2" {
			return errors.New("p2 fault")
		}
		return nil
	})
	if err := controller.StartBatch([]string{"p1", "p2"}); err == nil {
		t.Fatal("batch start should fail when p2 fails")
	}
	if controller.State("p1") == model.PumpRunning {
		t.Fatalf("p1 should be rolled back and not running, got %s", controller.State("p1"))
	}
}
