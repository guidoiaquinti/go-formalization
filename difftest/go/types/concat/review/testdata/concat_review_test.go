package types

import (
	"slices"
	"testing"
)

func TestGoLeanConcatReview(t *testing.T) {
	if got := concat(nil, -3); !slices.Equal(got, []int{-3}) {
		t.Fatalf("concat(nil, -3) = %v", got)
	}
	storage := []int{99, -4, 17, 81}
	input := storage[1:3]
	got := concat(input, 6)
	if !slices.Equal(got, []int{-4, 17, 6}) || storage[3] != 81 {
		t.Fatalf("result = %v, source = %v", got, storage)
	}
	got[1] = -9
	input[0] = 100
	if input[1] != 17 || got[0] != -4 {
		t.Fatalf("writes crossed between %v and %v", input, got)
	}

	// Appending directly is attractive when the input has spare capacity.
	mutated := append(input, 6)
	if storage[3] != 6 || &mutated[0] != &input[0] {
		t.Fatal("spare-capacity witness did not distinguish direct append")
	}
}
