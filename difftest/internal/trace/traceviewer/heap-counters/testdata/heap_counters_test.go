package traceviewer

import (
	"encoding/json"
	"errors"
	"fmt"
	"internal/trace/traceviewer/format"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestGoLeanHeapCounters(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_HEAP_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Lo, Hi, Ts                                  int64
		Failed                                      int
		Allocated, Goal, PrevAlloc, PrevGoal, Value uint64
		Want                                        string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("injected heap consumer failure")
	for i, tc := range cases {
		var results []string
		for op := range 3 {
			current := heapStats{heapAlloc: tc.Allocated, nextGC: tc.Goal}
			previous := heapStats{heapAlloc: tc.PrevAlloc, nextGC: tc.PrevGoal}
			e := Emitter{rangeStart: time.Duration(tc.Lo), rangeEnd: time.Duration(tc.Hi),
				heapStats: current, prevHeapStats: previous}
			emitted := "-"
			e.c.ConsumeViewerEvent = func(ev *format.Event, required bool) {
				arg, ok := ev.Arg.(*format.HeapCountersArg)
				want := &format.Event{Name: "Heap", Phase: "C", PID: 1, Time: ev.Time, Arg: ev.Arg}
				if !ok || required || emitted != "-" || e.prevHeapStats != previous || !reflect.DeepEqual(ev, want) {
					t.Fatalf("case %d op %d: unexpected callback %+v with previous state %+v", i, op, ev, e.prevHeapStats)
				}
				emitted = fmt.Sprintf("%d:%d:%d", math.Float64bits(ev.Time), arg.Allocated, arg.NextGC)
				if tc.Failed != 0 {
					panic(failure)
				}
			}
			got := func() (value any) {
				defer func() { value = recover() }()
				ts := time.Duration(tc.Ts)
				switch op {
				case 0:
					e.emitHeapCounters(ts)
				case 1:
					e.HeapAlloc(ts, tc.Value)
				case 2:
					e.HeapGoal(ts, tc.Value)
				}
				return nil
			}()
			if got != nil && got != failure {
				t.Fatalf("case %d op %d unexpected panic: %v", i, op, got)
			}
			results = append(results, fmt.Sprintf("%d:%d:%d:%d:%t:%s", e.heapStats.heapAlloc, e.heapStats.nextGC,
				e.prevHeapStats.heapAlloc, e.prevHeapStats.nextGC, got != nil, emitted))
		}
		if got := strings.Join(results, "|"); got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
}
