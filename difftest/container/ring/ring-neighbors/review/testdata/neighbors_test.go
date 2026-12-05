package ring

import "testing"

func TestGoLeanRingNeighborsReview(t *testing.T) {
	other := new(Ring)
	forward := &Ring{prev: other, Value: 13}
	if got := forward.Next(); got != forward || forward.next != forward ||
		forward.prev != forward || forward.Value != 13 {
		t.Fatal("Next must overwrite a prior backward link when the forward link is nil")
	}

	backward := &Ring{next: other, Value: 17}
	if got := backward.Prev(); got != nil || backward.next != other ||
		backward.prev != nil || backward.Value != 17 {
		t.Fatal("Prev must return the absent backward link when the forward link is present")
	}
}
