package traceviewer

import (
	"encoding/json"
	"errors"
	"internal/trace/traceviewer/format"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestGoLeanConsumerForwarding(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_FORWARD_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Consumer                     int
		Start, Stop                  int64
		Stored, ID                   uint64
		Present, FailInit, FailEvent int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("injected consumer panic")
	panics := func(call func()) (value any) {
		defer func() { value = recover() }()
		call()
		return nil
	}
	for i, tc := range cases {
		var event *format.Event
		if tc.Present != 0 {
			event = &format.Event{TID: tc.ID}
		}
		var units []string
		var forwarded []*format.Event
		var required []bool
		consumer := TraceConsumer{
			ConsumeTimeUnit: func(unit string) {
				units = append(units, unit)
				if tc.FailInit != 0 {
					panic(failure)
				}
			},
			ConsumeViewerEvent: func(ev *format.Event, mandatory bool) {
				forwarded = append(forwarded, ev)
				required = append(required, mandatory)
				if ev != nil {
					ev.TID++
				}
				if tc.FailEvent != 0 {
					panic(failure)
				}
			},
		}
		var calls [2]int
		sinks := [...]func(){func() { calls[0]++ }, func() { calls[1]++ }}
		consumer.Flush = sinks[tc.Consumer]
		var emitter *Emitter
		panicValue := panics(func() { emitter = NewEmitter(consumer, time.Duration(tc.Start), time.Duration(tc.Stop)) })
		if len(units) != 1 || units[0] != "ns" || len(forwarded) != 0 {
			t.Fatalf("case %d: NewEmitter callbacks units=%v events=%v", i, units, forwarded)
		}
		if tc.FailInit != 0 {
			if panicValue != failure || emitter != nil {
				t.Fatalf("case %d: NewEmitter panic %v, result %v", i, panicValue, emitter)
			}
			emitter = &Emitter{c: consumer}
		} else {
			if panicValue != nil || emitter == nil || emitter.rangeStart != time.Duration(tc.Start) ||
				emitter.rangeEnd != time.Duration(tc.Stop) || emitter.frameTree.children == nil ||
				emitter.resources == nil || emitter.tasks == nil || len(emitter.frameTree.children) != 0 ||
				len(emitter.resources) != 0 || len(emitter.tasks) != 0 {
				t.Fatalf("case %d: unexpected NewEmitter result %+v, panic %v", i, emitter, panicValue)
			}
			emitter.c.Flush()
			if calls[tc.Consumer] != 1 || calls[1-tc.Consumer] != 0 {
				t.Fatalf("case %d: wrong retained consumer", i)
			}
		}
		emitter.focusResource = tc.Stored
		emitter.Focus(tc.ID)
		if emitter.focusResource != tc.ID {
			t.Fatalf("case %d: wrong focus %d", i, emitter.focusResource)
		}
		var wantPanic any
		if tc.FailEvent != 0 {
			wantPanic = failure
		}
		if got := panics(func() { emitter.Event(event) }); got != wantPanic {
			t.Fatalf("case %d: Event panic %v, want %v", i, got, wantPanic)
		}
		if got := panics(func() { emitter.OptionalEvent(event) }); got != wantPanic {
			t.Fatalf("case %d: OptionalEvent panic %v, want %v", i, got, wantPanic)
		}
		if len(forwarded) != 2 || forwarded[0] != event || forwarded[1] != event ||
			len(required) != 2 || !required[0] || required[1] || len(units) != 1 ||
			(event != nil && event.TID != tc.ID+2) {
			t.Fatalf("case %d: event forwarding changed pointers or flags: %v, %v", i, forwarded, required)
		}
	}
	// Missing callback functions panic even when the event pointer is nil.
	e := Emitter{}
	for _, call := range []func(){func() { NewEmitter(TraceConsumer{}, 0, 0) },
		func() { e.Event(nil) }, func() { e.OptionalEvent(nil) }} {
		if _, ok := panics(call).(runtime.Error); !ok {
			t.Fatal("missing callback did not panic")
		}
	}
}
