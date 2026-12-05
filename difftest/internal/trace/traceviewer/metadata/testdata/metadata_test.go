package traceviewer

import (
	"encoding/json"
	"errors"
	"fmt"
	"internal/trace/traceviewer/format"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanMetadata(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_METADATA_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		PID, TID, Focus                             uint64
		Priority, Task, Resource, FailAt, FailFlush int
		Name                                        []byte
		Want                                        string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("injected metadata consumer failure")
	for i, tc := range cases {
		var events []string
		var flushed bool
		var failAt, failFlush int
		e := Emitter{resourceType: string(tc.Name), focusResource: tc.Focus}
		if tc.Task != 0 {
			e.tasks = map[uint64]task{tc.TID: {"T" + string(tc.Name), tc.Priority}}
		}
		if tc.Resource != 0 {
			e.resources = map[uint64]string{tc.TID: "R" + string(tc.Name)}
		}
		e.c.ConsumeViewerEvent = func(ev *format.Event, required bool) {
			want := &format.Event{Name: ev.Name, Phase: "M", PID: ev.PID, TID: ev.TID, Arg: ev.Arg}
			if !required || flushed || !reflect.DeepEqual(ev, want) {
				t.Fatalf("case %d: unexpected metadata event %+v", i, ev)
			}
			var value string
			switch arg := ev.Arg.(type) {
			case *format.NameArg:
				fields := make([]string, len(arg.Name))
				for j := range len(arg.Name) {
					fields[j] = strconv.Itoa(int(arg.Name[j]))
				}
				value = "n:" + strings.Join(fields, ",")
			case *format.SortIndexArg:
				value = fmt.Sprintf("s:%d", arg.Index)
			default:
				t.Fatalf("case %d: unexpected metadata argument %T", i, ev.Arg)
			}
			events = append(events, fmt.Sprintf("%s:%d:%d:%s", ev.Name, ev.PID, ev.TID, value))
			if len(events) == failAt {
				panic(failure)
			}
		}
		e.c.Flush = func() {
			if flushed {
				t.Fatalf("case %d: duplicate consumer flush", i)
			}
			flushed = true
			if failFlush != 0 {
				panic(failure)
			}
		}
		e.processMeta(tc.PID, string(tc.Name), tc.Priority)
		procs := strings.Join(events, ";")
		events = nil
		e.threadMeta(tc.PID, tc.TID, string(tc.Name), tc.Priority)
		threads := strings.Join(events, ";")
		events = nil
		failAt, failFlush = tc.FailAt, tc.FailFlush
		panicked := func() (value any) {
			defer func() { value = recover() }()
			e.Flush()
			return nil
		}()
		if panicked != nil && panicked != failure {
			t.Fatalf("case %d: unexpected panic %v", i, panicked)
		}
		got := fmt.Sprintf("%s|%s|%t:%t:%s", procs, threads, flushed, panicked != nil, strings.Join(events, ";"))
		if got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
}
