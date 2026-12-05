package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanSourceNameControl(t *testing.T) {
	fixtures := []struct {
		module   int
		offset   int32
		expected string
	}{
		{0, 0, ""},
		{0, 5, ""},
		{1, 0, ""},
		{2, 0, ""},
		{1, 5, "\xffé"},
		{1, 6, "é"},
		{1, 8, ""},
		{1, 9, "next"},
		{2, 5, "link"},
	}
	for mutation, wantFailures := range []int{0, 1, 2, 1, 5} {
		failures := 0
		for _, f := range fixtures {
			got, panicked := runtime.GoLeanSourceNameControl(f.module, mutation, f.offset)
			if got != f.expected || panicked {
				failures++
				if mutation == 0 {
					t.Logf("case %+v: got %q, panic %t", f, got, panicked)
				}
			}
		}
		if failures != wantFailures {
			t.Errorf("mutation %d: got %d failures, want %d", mutation, failures, wantFailures)
		}
	}
}
