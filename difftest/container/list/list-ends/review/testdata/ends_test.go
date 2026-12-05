package list

import "testing"

func TestGoLeanListEndsReview(t *testing.T) {
	front, back := &Element{Value: "front"}, &Element{Value: "back"}
	header := &List{len: -1}
	header.root.next, header.root.prev = front, back
	type outcome struct{ front, back *Element }
	negative := outcome{front, back}
	if got := (outcome{header.Front(), header.Back()}); got != negative {
		t.Fatal("negative nonzero length must return the distinct directional pointers")
	}
	header.len = 0
	if got := (outcome{header.Front(), header.Back()}); got != (outcome{}) {
		t.Fatal("zero length must mask both stored links")
	}

	// These two expected wrong outcomes must be distinct from the negative fixture.
	for _, wrong := range []outcome{{}, {back, front}} {
		if wrong == negative {
			t.Fatal("negative fixture fails to distinguish a nonpositive guard or swapped fields")
		}
	}
}
