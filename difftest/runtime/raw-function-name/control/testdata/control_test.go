package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanRawNameControl(t *testing.T) {
	wantNames := []string{"", "", "pkg.é[shape]", "tail", ""}
	wantFailures := []int{0, 1, 1, 2, 3}
	for mutation, want := range wantFailures {
		failures := 0
		for i, name := range wantNames {
			got, panicked := runtime.GoLeanRawNameControl(mutation, i)
			if got != name || panicked {
				failures++
				if mutation == 0 {
					t.Logf("case %d: got %q, panic %t, want %q", i, got, panicked, name)
				}
			}
		}
		if failures != want {
			t.Errorf("mutation %d: %d failures, want %d", mutation, failures, want)
		}
	}
}
