package ring

import "testing"

func TestGoLeanRingInitReview(t *testing.T) {
	left, right, value := new(Ring), new(Ring), new(int)
	*value = 37
	receiver := &Ring{prev: left, next: right, Value: value}
	got := receiver.init()
	if got != receiver || receiver.prev != receiver || receiver.next != receiver || receiver.Value != value {
		t.Fatal("init must return the receiver, overwrite both existing links and retain the payload identity")
	}
}
