package rotate

import (
	"testing"

	"sewagepumpcontrol/internal/pump"
)

func TestNextOrderIsIndependent(t *testing.T) {
	controller := pump.NewController("s", []string{"p1", "p2", "p3"})
	rotator := NewRotator("s", controller)
	order := rotator.NextOrder()
	order[0] = "CORRUPTED"
	next := rotator.NextOrder()
	if next[0] == "CORRUPTED" {
		t.Fatal("next order shares backing array with internal order")
	}
}
