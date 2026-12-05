package tar

import (
	"slices"
	"testing"
)

func TestGoLeanReviewSparseInvert(t *testing.T) {
	input := []sparseEntry{{1, 0}, {3, 5}, {8, 4}}
	want := []sparseEntry{{0, 3}, {12, 0}}
	got := invertSparseEntries(input, 12)
	if !slices.Equal(got, want) {
		t.Fatalf("complement = %v, want %v", got, want)
	}
	if &got[0] != &input[0] || input[2] != (sparseEntry{8, 4}) {
		t.Fatal("compaction changed backing storage or the untouched tail")
	}

	input = []sparseEntry{{3, 5}}
	want = []sparseEntry{{0, 3}, {8, 4}}
	got = invertSparseEntries(input, 12)
	if !slices.Equal(got, want) {
		t.Fatalf("complement with trailing gap = %v, want %v", got, want)
	}
	if &got[0] == &input[0] || input[0] != (sparseEntry{0, 3}) {
		t.Fatal("expected final append to allocate after writing the first gap")
	}
}
