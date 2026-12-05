package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanFindModuleDataControl(t *testing.T) {
	ranges := runtime.GoLeanModuleTextRanges()
	low, high := ^uintptr(0), uintptr(0)
	lowID, highID := 0, 0
	for i, r := range ranges {
		if r.Low >= r.High {
			continue
		}
		if r.Low < low {
			low, lowID = r.Low, i+1
		}
		if r.High > high {
			high, highID = r.High, i+1
		}
	}
	if lowID == 0 || highID == 0 || low == 0 || high-low < 2 {
		t.Fatalf("no ordinary nonempty native text envelope: [%#x, %#x)", low, high)
	}
	fixtures := []struct {
		pc       uintptr
		expected int
	}{
		{low - 1, 0},
		{low, lowID},
		{high - 1, highID},
		{high, 0},
	}
	// Check the two predicates independently using the envelope endpoints.
	// At the minimum start and maximum end, no later native module can
	// compensate for excluding the former or including the latter.
	controls := []struct {
		name   string
		lookup func(uintptr) int
	}{
		{"pinned", runtime.GoLeanFindModuleData},
		{"exclude low", func(pc uintptr) int {
			for i, r := range ranges {
				if r.Low < pc && pc < r.High {
					return i + 1
				}
			}
			return 0
		}},
		{"include high", func(pc uintptr) int {
			for i, r := range ranges {
				if r.Low <= pc && pc <= r.High {
					return i + 1
				}
			}
			return 0
		}},
		{"return first for all PCs", func(uintptr) int { return 1 }},
	}
	for index, ctrl := range controls {
		var mismatches [4]bool
		for i, w := range fixtures {
			mismatches[i] = ctrl.lookup(w.pc) != w.expected
		}
		switch index {
		case 0:
			if mismatches != ([4]bool{}) {
				t.Errorf("%s: wrong boundary results %v", ctrl.name, mismatches)
			}
		case 1:
			if !mismatches[1] {
				t.Errorf("%s: minimum start passed", ctrl.name)
			}
		case 2:
			if !mismatches[3] {
				t.Errorf("%s: maximum end passed", ctrl.name)
			}
		case 3:
			if !mismatches[0] || !mismatches[3] {
				t.Errorf("%s: outer boundary passed", ctrl.name)
			}
		}
	}
}
