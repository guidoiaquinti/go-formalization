package traceviewer

import (
	"encoding/json"
	"internal/trace/traceviewer/format"
	"math"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestGoLeanArrows(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_ARROW_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Lo, Hi, Start, Stop               int64
		Sequence, Section, Source, Target uint64
		Stack, Rule                       int
		Name                              []byte
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		start, stop := float64(tc.Start)/1000, float64(tc.Stop)/1000
		if math.Float64bits(viewerTime(time.Duration(tc.Start))) != math.Float64bits(start) ||
			math.Float64bits(viewerTime(time.Duration(tc.Stop))) != math.Float64bits(stop) {
			t.Fatalf("case %d: unexpected viewerTime result", i)
		}
		for op := range 3 {
			var events []*format.Event
			var calls []uint64
			e := Emitter{arrowSeq: tc.Sequence, rangeStart: time.Duration(tc.Lo), rangeEnd: time.Duration(tc.Hi)}
			e.c.ConsumeViewerEvent = func(ev *format.Event, required bool) {
				if required {
					t.Fatalf("case %d op %d: unexpected required event", i, op)
				}
				events = append(events, ev)
			}
			if tc.Rule != 0 {
				e.filter = func(id uint64) bool {
					calls = append(calls, id)
					return tc.Rule == 1 || tc.Rule == 2 && id == tc.Source
				}
			}
			a := ArrowEvent{Name: string(tc.Name), Start: time.Duration(tc.Start), End: time.Duration(tc.Stop),
				FromResource: tc.Source, FromStack: tc.Stack, ToResource: tc.Target}
			var wantCalls []uint64
			var section uint64
			allowed := true
			switch op {
			case 0:
				e.Arrow(a)
				if tc.Rule != 0 {
					wantCalls = append(wantCalls, tc.Source)
					if tc.Rule != 3 {
						wantCalls = append(wantCalls, tc.Target)
					}
				}
				allowed = tc.Rule != 3 && (tc.Rule != 2 || tc.Source == tc.Target)
				section = format.ProcsSection
			case 1:
				e.TaskArrow(a)
				section = format.TasksSection
			case 2:
				e.arrow(a, tc.Section)
				section = tc.Section
			}
			id := tc.Sequence
			var want []*format.Event
			if allowed && min(tc.Start, tc.Stop) >= tc.Lo && max(tc.Start, tc.Stop) <= tc.Hi {
				id++
				want = []*format.Event{
					{Name: a.Name, Phase: "s", TID: tc.Source, PID: section, ID: id, Time: start, Stack: tc.Stack},
					{Name: a.Name, Phase: "t", TID: tc.Target, PID: section, ID: id, Time: stop},
				}
			}
			if e.arrowSeq != id || !slices.Equal(calls, wantCalls) || !reflect.DeepEqual(events, want) ||
				(len(events) == 2 && events[0] == events[1]) {
				t.Fatalf("case %d op %d: sequence %d, callbacks %v, events %+v; want %d, %v, %+v", i, op, e.arrowSeq, calls, events, id, wantCalls, want)
			}
		}
	}
}
