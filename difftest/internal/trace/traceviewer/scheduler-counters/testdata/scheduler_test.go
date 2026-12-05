package traceviewer

import (
	"encoding/json"
	"errors"
	"fmt"
	"internal/trace/traceviewer/format"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGoLeanSchedulerCounters(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_SCHEDULER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Lo, Hi, Ts, Delta              int64
		Failed, Source, Target, Thread int
		G, PrevG                       [5]int64
		T, PrevT                       [3]int64
		Want                           string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	counters := func(values []int64) string {
		fields := make([]string, len(values))
		for i, v := range values {
			fields[i] = strconv.FormatInt(v, 10)
		}
		return strings.Join(fields, ",")
	}
	failure := errors.New("injected counter consumer failure")
	for i, tc := range cases {
		var results []string
		for op := range 2 {
			e := Emitter{rangeStart: time.Duration(tc.Lo), rangeEnd: time.Duration(tc.Hi),
				gstates: tc.G, prevGstates: tc.PrevG, threadStats: tc.T, prevThreadStats: tc.PrevT}
			event := "-"
			e.c.ConsumeViewerEvent = func(ev *format.Event, required bool) {
				if required || event != "-" || ev.PID != 1 || ev.Phase != "C" ||
					e.prevGstates != tc.PrevG || e.prevThreadStats != tc.PrevT {
					t.Fatalf("case %d op %d unexpected counter callback %+v", i, op, ev)
				}
				switch arg := ev.Arg.(type) {
				case *format.GoroutineCountersArg:
					if op != 0 || ev.Name != "Goroutines" {
						t.Fatalf("case %d: unexpected goroutine counter %+v", i, ev)
					}
					event = fmt.Sprintf("%d:%d,%d,%d", math.Float64bits(ev.Time), arg.Running, arg.Runnable, arg.GCWaiting)
				case *format.ThreadCountersArg:
					if op != 1 || ev.Name != "Threads" {
						t.Fatalf("case %d: unexpected thread counter %+v", i, ev)
					}
					event = fmt.Sprintf("%d:%d,%d", math.Float64bits(ev.Time), arg.Running, arg.InSyscall)
				default:
					t.Fatalf("case %d: unexpected counter argument %T", i, ev.Arg)
				}
				if tc.Failed != 0 {
					panic(failure)
				}
			}
			value := func() (value any) {
				defer func() { value = recover() }()
				if op == 0 {
					e.GoroutineTransition(time.Duration(tc.Ts), GState(tc.Source), GState(tc.Target))
				} else {
					e.IncThreadStateCount(time.Duration(tc.Ts), ThreadState(tc.Thread), tc.Delta)
				}
				return nil
			}()
			code := 0
			switch {
			case value == failure:
				code = 1
			case value != nil:
				if _, ok := value.(runtime.Error); !ok {
					t.Fatalf("case %d unexpected panic: %v", i, value)
				}
				code = 2
			}
			current, prev := e.gstates[:], e.prevGstates[:]
			if op != 0 {
				current, prev = e.threadStats[:], e.prevThreadStats[:]
			}
			results = append(results, fmt.Sprintf("%d:%s:%s:%s", code, counters(current), counters(prev), event))
		}
		if got := strings.Join(results, "|"); got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
}
