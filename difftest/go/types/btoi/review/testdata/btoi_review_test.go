package types

import "testing"

func TestGoLeanBtoiReview(t *testing.T) {
	var mask int
	for i, value := range []bool{true, false, true, true, false} {
		mask |= btoi(value) << i
	}
	if mask != 13 {
		t.Errorf("Go btoi produced bit mask %b, want 01101", mask)
	}
}
