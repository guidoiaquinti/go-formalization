package traceviewer

import (
	"encoding/json"
	"fmt"
	"internal/trace"
	"math"
	"os"
	"testing"
	"time"
)

func TestGoLeanLinkedWindow(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_LINKED_WINDOW_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Time, Duration int64
		Util           uint64
		Ranges         []struct {
			Start, Stop int
			EndTime     int64
		}
		Want string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		var m mmu
		for _, r := range tc.Ranges {
			m.ranges = append(m.ranges, Range{Start: r.Start, End: r.Stop, EndTime: r.EndTime})
		}
		got := m.newLinkedUtilWindow(trace.UtilWindow{Time: tc.Time, MutatorUtil: math.Float64frombits(tc.Util)}, time.Duration(tc.Duration))
		if result := fmt.Sprintf("%d|%d|%s", got.Time, math.Float64bits(got.MutatorUtil), got.URL); result != tc.Want {
			t.Fatalf("case %d: linked window %q, want %q", i, result, tc.Want)
		}
	}
}
