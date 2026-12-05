package sync_test

import (
	"internal/sync"
	"testing"
	_ "unsafe"
)

// runtime.nanotime exposes the underlying clock to external packages.
//
//go:linkname goLeanClockOracle runtime.nanotime
func goLeanClockOracle() int64

func TestGoLeanInternalRuntimeNanotime(t *testing.T) {
	first := sync.GoLeanRuntimeNanotime()
	for i := range 60007 {
		before := goLeanClockOracle()
		got := sync.GoLeanRuntimeNanotime()
		after := goLeanClockOracle()
		if got < before || got > after {
			t.Fatalf("profile %d: reading %d outside [%d, %d]", i, got, before, after)
		}
	}
	last := sync.GoLeanRuntimeNanotime()
	if last <= first {
		t.Fatalf("expected observable clock progress, first=%d last=%d", first, last)
	}
}
