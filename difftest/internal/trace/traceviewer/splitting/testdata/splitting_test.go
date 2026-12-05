package traceviewer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"internal/trace/traceviewer/format"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanSplitting(t *testing.T) {
	t.Run("adjacent-ranges-overlap", replayAdjacentRanges)
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_SPLIT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Limit, Required int
		Frames          [2]string
		Events          []struct {
			Name  string `json:"name"`
			Phase string `json:"ph"`
			Time  int    `json:"ts"`
			PID   uint64 `json:"pid"`
			TID   uint64 `json:"tid"`
			Stack int    `json:"sf"`
			End   int    `json:"esf"`
		}
		Want string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		s, c := SplittingTraceConsumer(tc.Limit)
		c.ConsumeTimeUnit("ns")
		c.ConsumeViewerFrame("1", format.Frame{Name: tc.Frames[0]})
		c.ConsumeViewerFrame("2", format.Frame{Name: tc.Frames[1], Parent: 1})
		if tc.Required != 0 {
			c.ConsumeViewerEvent(&format.Event{Name: "required", Phase: "M", Time: -51, Stack: tc.Required}, true)
		}
		for _, ev := range tc.Events {
			c.ConsumeViewerEvent(&format.Event{Name: ev.Name, Phase: ev.Phase, Time: float64(ev.Time), PID: ev.PID, TID: ev.TID, Stack: ev.Stack, EndStack: ev.End}, false)
		}
		c.Flush()
		var rows []string
		for _, r := range s.Ranges {
			rows = append(rows, fmt.Sprintf("%d:%d:%d:%d:%s", r.Start, r.End, r.StartTime, r.EndTime, r.Name))
		}
		if got := "ranges|" + strings.Join(rows, ";"); got != tc.Want {
			t.Fatalf("case %d: ranges %q, want %q", i, got, tc.Want)
		}
	}
}

// Adjacent ranges should partition the optional events. On the pinned Go
// version, the viewer's inclusive end also includes the next range's first event.
func replayAdjacentRanges(t *testing.T) {
	input := []format.Event{{Name: "A", Phase: "I", Time: 1}, {Name: "B", Phase: "I", Time: 2}, {Name: "C", Phase: "I", Time: 3}}
	s, c := SplittingTraceConsumer(1)
	for i := range input {
		c.ConsumeViewerEvent(&input[i], false)
	}
	c.Flush()
	if len(s.Ranges) != 3 {
		t.Fatalf("expected three split ranges, got %+v", s.Ranges)
	}
	var actual [][]string
	for _, r := range s.Ranges {
		var output bytes.Buffer
		view := ViewerDataTraceConsumer(&output, int64(r.Start), int64(r.End))
		view.ConsumeTimeUnit("ns")
		for i := range input {
			view.ConsumeViewerEvent(&input[i], false)
		}
		view.Flush()
		var parsed format.Data
		if err := json.Unmarshal(output.Bytes(), &parsed); err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, event := range parsed.Events {
			names = append(names, event.Name)
		}
		actual = append(actual, names)
	}
	expected := [][]string{{"A"}, {"B"}, {"C"}}
	pinned := [][]string{{"A", "B"}, {"B", "C"}, {"C"}}
	if slices.EqualFunc(actual, expected, slices.Equal[[]string]) || !slices.EqualFunc(actual, pinned, slices.Equal[[]string]) {
		t.Fatalf("adjacent-range witness changed: got %v, expected disjoint %v, pinned overlap %v", actual, expected, pinned)
	}
	t.Logf("adjacent split ranges currently give %v; expected disjoint ranges %v", actual, expected)
}
