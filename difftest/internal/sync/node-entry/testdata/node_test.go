package sync_test

import (
	"internal/sync"
	"runtime"
	"testing"
)

func TestGoLeanNodeEntry(t *testing.T) {
	if matched, raised := sync.GoLeanNodeEntry(1); !matched || raised != nil {
		t.Fatalf("entry header: matched=%t, panic=%v", matched, raised)
	}
	if _, raised := sync.GoLeanNodeEntry(2); raised != "called entry on non-entry node" {
		t.Fatalf("indirect header: unexpected panic %v", raised)
	}
	if _, raised := sync.GoLeanNodeEntry(0); !isGoLeanRuntimeError(raised) {
		t.Fatalf("nil header: unexpected panic %v", raised)
	}
	if matched, raised := sync.GoLeanNodeIndirect(2); !matched || raised != nil {
		t.Fatalf("indirect header: matched=%t, panic=%v", matched, raised)
	}
	if _, raised := sync.GoLeanNodeIndirect(1); raised != "called indirect on entry node" {
		t.Fatalf("entry header: unexpected panic %v", raised)
	}
	if _, raised := sync.GoLeanNodeIndirect(0); !isGoLeanRuntimeError(raised) {
		t.Fatalf("nil header: unexpected panic %v", raised)
	}
}

func isGoLeanRuntimeError(raised any) bool {
	_, ok := raised.(runtime.Error)
	return ok
}
