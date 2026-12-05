package sync_test

import (
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"testing"
)

func TestGoLeanRegisterPoolCleanup(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	defer sync.GoLeanRestorePoolCleanup()
	var first, second atomic.Int32
	sync.GoLeanRegisterPoolCleanup(func() { first.Add(1) })
	runtime.GC()
	if a, b := first.Load(), second.Load(); a != 1 || b != 0 {
		t.Fatalf("first registration: callback counts = (%d, %d), want (1, 0)", a, b)
	}
	sync.GoLeanRegisterPoolCleanup(func() { second.Add(1) })
	runtime.GC()
	if a, b := first.Load(), second.Load(); a != 1 || b != 1 {
		t.Fatalf("replacement: callback counts = (%d, %d), want (1, 1)", a, b)
	}
	sync.GoLeanRegisterPoolCleanup(nil)
	runtime.GC()
	if a, b := first.Load(), second.Load(); a != 1 || b != 1 {
		t.Fatalf("cleared registration: callback counts = (%d, %d), want (1, 1)", a, b)
	}
}
