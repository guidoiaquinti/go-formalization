package sync_test

import (
	"runtime"
	"sync"
	"testing"
)

func TestGoLeanRuntimeProcPin(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	for _, processors := range []int{1, 2} {
		runtime.GOMAXPROCS(processors)
		for depth := 1; depth <= 8; depth++ {
			for range 64 {
				ids := sync.GoLeanRuntimeProcPin(depth)
				if ids[0] < 0 || ids[0] >= processors {
					t.Fatalf("GOMAXPROCS=%d depth=%d: P ID %d out of range", processors, depth, ids[0])
				}
				for i, id := range ids[:depth] {
					if id != ids[0] {
						t.Fatalf("GOMAXPROCS=%d depth=%d: nested pin %d returned P %d, want %d", processors, depth, i, id, ids[0])
					}
				}
				runtime.Gosched()
			}
		}
	}
}
