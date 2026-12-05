package tar

import (
	"slices"
	"testing"
)

func TestGoLeanReviewSparseAlignment(t *testing.T) {
	input := []sparseEntry{{1, 15}, {513, 1024}, {1540, 511}}
	want := []sparseEntry{{1024, 512}, {2048, 3}}
	got := alignSparseEntries(input, 2051)
	if !slices.Equal(got, want) {
		t.Fatalf("rounded and compacted ranges = %v, want %v", got, want)
	}
	if cap(got) != cap(input) || &got[0] != &input[0] || input[2] != (sparseEntry{1540, 511}) {
		t.Fatalf("compaction changed backing storage or entries past the returned length")
	}

	exact := []sparseEntry{{1540, 511}}
	if got := alignSparseEntries(exact, 2052); len(got) != 0 {
		t.Fatalf("nonterminal endpoint must round down and empty the interval, got %v", got)
	}
}
