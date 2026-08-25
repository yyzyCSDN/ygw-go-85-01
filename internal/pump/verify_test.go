package pump

import (
	"testing"

	"sewagepumpcontrol/internal/model"
)

func TestEmptyPumpNoNilPanic(t *testing.T) {
	controller := NewController("s", []string{"p1"})
	pump, err := controller.Get("missing")
	if err == nil && pump == nil {
		t.Fatal("unregistered pump should return a non-nil error")
	}
	if err != model.ErrPumpNotFound {
		t.Fatalf("expected ErrPumpNotFound, got %v", err)
	}
}
