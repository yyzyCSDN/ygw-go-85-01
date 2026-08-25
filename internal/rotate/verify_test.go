package rotate

import (
	"sync"
	"testing"

	"sewagepumpcontrol/internal/pump"
)

func TestRotateStateConsistent(t *testing.T) {
	controller := pump.NewController("s", []string{"p1", "p2", "p3"})
	rotator := NewRotator("s", controller)
	var wg sync.WaitGroup
	for i := 0; i < 60; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = rotator.Rotate()
		}()
	}
	wg.Wait()
	if rotator.Primary() == "" {
		t.Fatal("primary should be set after rotation")
	}
}
