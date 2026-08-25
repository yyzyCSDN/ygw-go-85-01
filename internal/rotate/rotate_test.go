package rotate

import (
	"testing"

	"sewagepumpcontrol/internal/pump"
)

func newTestRotator(t *testing.T, ids []string) *Rotator {
	t.Helper()
	controller := pump.NewController("station-1", ids)
	// Without a confirm source, Controller.Start confirms immediately, so
	// Rotate() can move the primary pointer without timing out.
	controller.SetConfirmSource(nil)
	return NewRotator("station-1", controller)
}

// TestNextOrderIsIndependentCopy reproduces the slice-aliasing bug where the
// pending rotation order shared r.order's backing array. An in-place edit of
// the returned pending order must not corrupt the internal rotation order,
// otherwise adjacent rotation steps collapse onto the same pump.
func TestNextOrderIsIndependentCopy(t *testing.T) {
	ids := []string{"p1", "p2", "p3", "p4"}
	r := newTestRotator(t, ids)

	wantInternal := append([]string(nil), r.order...)

	pending := r.NextOrder()
	if len(pending) != len(ids) {
		t.Fatalf("NextOrder() len = %d, want %d", len(pending), len(ids))
	}

	// Simulate a caller mutating the pending order in place. Before the fix,
	// because pending aliases r.order, this corrupted the internal order.
	for i := range pending {
		pending[i] = "tampered"
	}

	// The internal order must be untouched.
	for i, id := range r.order {
		if id != wantInternal[i] {
			t.Fatalf("internal order corrupted: r.order[%d] = %q, want %q (pending aliases r.order)", i, id, wantInternal[i])
		}
	}
}

// TestNextOrderRotatesWithoutRepeats drives Rotate() repeatedly and asserts
// that consecutive steps never land on the same pump, which is the user-facing
// symptom of the aliasing bug once the returned order has been edited in place.
func TestNextOrderRotatesWithoutRepeats(t *testing.T) {
	ids := []string{"p1", "p2", "p3", "p4"}
	r := newTestRotator(t, ids)

	var prev string
	for i := 0; i < len(ids)*2; i++ {
		// Caller takes the pending order and, as before, may mutate its copy.
		_ = r.NextOrder()

		next, err := r.Rotate()
		if err != nil {
			t.Fatalf("Rotate() step %d: %v", i, err)
		}
		if prev == next {
			t.Fatalf("step %d: consecutive rotation onto same pump %q", i, next)
		}
		prev = next
	}
}
