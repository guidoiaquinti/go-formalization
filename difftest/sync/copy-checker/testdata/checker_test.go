package sync_test

import (
	"runtime"
	"sync"
	"testing"
)

func TestGoLeanCopyChecker(t *testing.T) {
	if _, raised := sync.GoLeanCopyChecker(0); raised == nil {
		t.Fatal("nil checker returned normally")
	} else if _, ok := raised.(runtime.Error); !ok {
		t.Fatalf("nil checker raised %v", raised)
	}
	for _, profile := range []int{1, 2} {
		if matched, raised := sync.GoLeanCopyChecker(profile); !matched || raised != nil {
			t.Fatalf("profile %d: self pointer matched=%t, panic=%v", profile, matched, raised)
		}
	}
	if kept, raised := sync.GoLeanCopyChecker(3); !kept || raised != "sync.Cond is copied" {
		t.Fatalf("copied checker: saved pointer preserved=%t, panic=%v", kept, raised)
	}
}
