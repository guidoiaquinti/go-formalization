package doc

import (
	"strings"
	"testing"
)

func TestGoLeanDocNamePartsReview(t *testing.T) {
	allStarFailures, firstCloseFailures := 0, 0
	for _, test := range []struct {
		input, star, plain string
	}{
		{"", "", ""},
		{"**T", "*T", "**T"},
		{"T*", "T*", "T*"},
		{"*\xff", "\xff", "*\xff"},
		{"T[A[B]]_ok", "T[A[B]]_ok", "T_ok"},
		{"A[B]C[D]E", "A[B]C[D]E", "AE"},
		{"]X[", "]X[", "]XX["},
		{"T[A", "T[A", "T[A"},
		{"T]A", "T]A", "T]A"},
	} {
		if got := removeStar(test.input); got != test.star {
			t.Fatalf("removeStar(%q) = %q, want %q", test.input, got, test.star)
		}
		if got := nameWithoutInst(test.input); got != test.plain {
			t.Fatalf("nameWithoutInst(%q) = %q, want %q", test.input, got, test.plain)
		}
		if strings.TrimLeft(test.input, "*") != test.star {
			allStarFailures++
		}
		plain := test.input
		if start, stop := strings.IndexByte(test.input, '['), strings.IndexByte(test.input, ']'); start >= 0 && stop >= 0 {
			plain = test.input[:start] + test.input[stop+1:]
		}
		if plain != test.plain {
			firstCloseFailures++
		}
	}
	if allStarFailures != 1 || firstCloseFailures != 2 {
		t.Fatalf("mutant failures: all stars=%d, first close=%d, want 1 and 2", allStarFailures, firstCloseFailures)
	}
}
