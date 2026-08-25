package rotate

import (
	"errors"
	"testing"

	"sewagepumpcontrol/internal/model"
	"sewagepumpcontrol/internal/pump"
)

func TestSwitchRollbackKeepsOneRunning(t *testing.T) {
	controller := pump.NewController("s", []string{"p1", "p2"})
	_ = controller.Start("p1")
	controller.SetStartFn(func(stationID, pumpID string) error {
		if pumpID == "p2" {
			return errors.New("p2 fault")
		}
		return nil
	})
	rotator := NewRotator("s", controller)
	if err := rotator.SwitchTo("p2"); err == nil {
		t.Fatal("switch should fail when p2 fails")
	}
	if controller.State("p1") != model.PumpRunning {
		t.Fatalf("p1 should still be running after rollback, got %s", controller.State("p1"))
	}
}
