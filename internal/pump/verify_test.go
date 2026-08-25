package pump

import (
	"context"
	"testing"
	"time"

	"sewagepumpcontrol/internal/model"
)

func TestStartCancellationPropagates(t *testing.T) {
	controller := NewController("s", []string{"p1"})
	controller.SetConfirmSource(func(pumpID string) <-chan bool {
		return make(chan bool)
	})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		_ = controller.StartBatchContext(ctx, []string{"p1"})
	}()
	time.Sleep(30 * time.Millisecond)
	cancel()
	time.Sleep(40 * time.Millisecond)
	if controller.State("p1") != model.PumpIdle {
		t.Fatalf("pump should revert to idle after cancel, got %s", controller.State("p1"))
	}
}
