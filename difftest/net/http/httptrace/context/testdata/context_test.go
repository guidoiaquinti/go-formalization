package httptrace

import (
	"bytes"
	"context"
	"fmt"
	"internal/nettrace"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanHttpTraceContext(t *testing.T) {
	makeTrace := func(mask int) *ClientTrace {
		if mask >= 32 {
			return nil
		}
		trace := &ClientTrace{}
		if mask&1 != 0 {
			trace.DNSStart = func(DNSStartInfo) {}
		}
		if mask&2 != 0 {
			trace.DNSDone = func(DNSDoneInfo) {}
		}
		if mask&4 != 0 {
			trace.ConnectStart = func(string, string) {}
		}
		if mask&8 != 0 {
			trace.ConnectDone = func(string, string, error) {}
		}
		if mask&16 != 0 {
			trace.GotConn = func(GotConnInfo) {}
		}
		return trace
	}
	readMask := func(trace *ClientTrace) int {
		mask := 0
		if trace.DNSStart != nil {
			mask |= 1
		}
		if trace.DNSDone != nil {
			mask |= 2
		}
		if trace.ConnectStart != nil {
			mask |= 4
		}
		if trace.ConnectDone != nil {
			mask |= 8
		}
		if trace.GotConn != nil {
			mask |= 16
		}
		return mask
	}
	type markerKey struct{}
	var rows bytes.Buffer
	for old := range 35 {
		for fresh := range 33 {
			parent := context.WithValue(context.Background(), markerKey{}, 17)
			oldTrace := makeTrace(old)
			switch {
			case old < 33:
				parent = context.WithValue(parent, clientEventContextKey{}, oldTrace)
			case old == 33:
				parent = context.WithValue(parent, clientEventContextKey{}, "wrong type")
			}
			if ContextClientTrace(parent) != oldTrace {
				t.Fatalf("incorrect parent trace for %d", old)
			}
			mask := "-"
			oldBits := 0
			if oldTrace != nil {
				mask = strconv.Itoa(readMask(oldTrace))
				oldBits = old
			}
			oldHooks := oldTrace.hasNetHooks()
			if oldHooks != (oldBits&15 != 0) {
				t.Fatalf("incorrect old net hooks for %d", old)
			}
			fmt.Fprintf(&rows, "%d %d|%s %t ", old, fresh, mask, oldHooks)
			trace := makeTrace(fresh)
			if trace == nil {
				func() {
					defer func() {
						if got := recover(); got != "nil trace" {
							t.Fatalf("expected nil trace panic, got %v", got)
						}
					}()
					WithClientTrace(parent, nil)
				}()
				rows.WriteString("panic\n")
				continue
			}
			child := WithClientTrace(parent, trace)
			if ContextClientTrace(child) != trace || ContextClientTrace(parent) != oldTrace || child.Value(markerKey{}) != 17 {
				t.Fatalf("context identity or inheritance failed for old=%d fresh=%d", old, fresh)
			}
			combined := readMask(trace)
			network, _ := child.Value(nettrace.TraceKey{}).(*nettrace.Trace)
			if combined != oldBits|fresh || (network != nil) != (combined&15 != 0) {
				t.Fatalf("incorrect hook registration old=%d fresh=%d", old, fresh)
			}
			if network != nil && ((network.DNSStart != nil) != (combined&1 != 0) ||
				(network.DNSDone != nil) != (combined&2 != 0) || (network.ConnectStart != nil) != (combined&4 != 0) ||
				(network.ConnectDone != nil) != (combined&8 != 0)) {
				t.Fatalf("incorrect network hook mask for %d", combined)
			}
			fmt.Fprintf(&rows, "%d %t\n", combined, network != nil)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_HTTPTRACE_CONTEXT_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
