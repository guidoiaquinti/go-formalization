package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanInlineMarkerControl(t *testing.T) {
	fixtures := []struct {
		entry    uint32
		name     int32
		expected bool
	}{
		{0, -1, false},
		{0x80000000, 0, false},
		{0x00ffffff, 0, false},
		{0x7fffffff, -1, false},
		{0xfffffffe, 0, false},
		{0xffffffff, 0, true},
		{0xffffffff, -1, true},
	}
	for mutation, wantFailures := range []int{0, 2, 2, 3, 3} {
		failures := 0
		for _, f := range fixtures {
			if runtime.GoLeanInlineMarkerControl(f.entry, f.name, mutation) != f.expected {
				failures++
			}
		}
		if failures != wantFailures {
			t.Errorf("mutation %d: got %d failures, want %d", mutation, failures, wantFailures)
		}
	}
}
