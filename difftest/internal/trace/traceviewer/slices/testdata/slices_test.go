package traceviewer

import (
	"encoding/json"
	"fmt"
	"internal/trace/traceviewer/format"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGoLeanSlices(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_SLICE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Lo, Hi, Start, Duration   int64
		Resource, Sequence, Color uint64
		Stack, Ending, Arg, Rule  int
		Name                      []byte
		Want                      string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	text := func(data string) string {
		fields := make([]string, len(data))
		for i := range len(data) {
			fields[i] = strconv.Itoa(int(data[i]))
		}
		return strings.Join(fields, ",")
	}
	for i, tc := range cases {
		var events []*format.Event
		var calls []uint64
		e := Emitter{rangeStart: time.Duration(tc.Lo), rangeEnd: time.Duration(tc.Hi), asyncSliceSeq: tc.Sequence}
		e.c.ConsumeViewerEvent = func(ev *format.Event, required bool) {
			if required || ev.BindPoint != "" {
				t.Fatalf("case %d: unexpected required flag or bind point", i)
			}
			events = append(events, ev)
		}
		if tc.Rule != 0 {
			e.filter = func(id uint64) bool {
				calls = append(calls, id)
				return tc.Rule == 1 && id == tc.Resource
			}
		}
		argToken := new(int)
		*argToken = tc.Arg
		s := SliceEvent{Name: string(tc.Name), Ts: time.Duration(tc.Start), Dur: time.Duration(tc.Duration),
			Resource: tc.Resource, Stack: tc.Stack, EndStack: tc.Ending, Arg: argToken}
		render := func() string {
			rows := make([]string, len(events))
			for j, ev := range events {
				arg := 0
				if ev.Arg != nil {
					if ev.Arg != argToken {
						t.Fatalf("case %d: changed arg identity", i)
					}
					arg = *argToken + 1
				}
				rows[j] = fmt.Sprintf("%s:%s:%d:%d:%d:%d:%d:%d:%d:%d:%s:%s:%s", text(ev.Name), ev.Phase,
					math.Float64bits(ev.Time), math.Float64bits(ev.Dur), ev.PID, ev.TID, ev.ID, ev.Stack, ev.EndStack, arg,
					text(ev.Category), text(ev.Scope), ev.Cname)
			}
			events = nil
			return strings.Join(rows, ";")
		}
		one := func() string {
			if len(events) == 0 {
				return "-"
			}
			return render()
		}
		called := func() bool {
			if len(calls) > 1 || len(calls) == 1 && calls[0] != tc.Resource {
				t.Fatalf("case %d: filter calls %v", i, calls)
			}
			result := len(calls) != 0
			calls = nil
			return result
		}
		e.slice(s, 7, "explicit")
		internal := one()
		if called() {
			t.Fatalf("case %d: internal slice called filter", i)
		}
		e.Slice(s)
		regular := fmt.Sprintf("%t:%s", called(), one())
		e.TaskSlice(s)
		task := one()
		if called() {
			t.Fatalf("case %d: task slice called filter", i)
		}
		e.AsyncSlice(AsyncSliceEvent{SliceEvent: s, Category: "c", Scope: "s", TaskColorIndex: tc.Color})
		async := fmt.Sprintf("%t:%d:%s", called(), e.asyncSliceSeq, render())
		e.Instant(InstantEvent{Ts: s.Ts, Name: s.Name, Category: "c", Resource: s.Resource, Stack: s.Stack, Arg: s.Arg})
		instant := fmt.Sprintf("%t:%s", called(), one())
		got := strings.Join([]string{pickTaskColor(tc.Resource), internal, regular, task, async, instant}, "|")
		if got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
}
