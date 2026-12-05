package sync_test

import (
	"math"
	"runtime"
	"sync"
	"testing"
)

func TestGoLeanWaitGroupDone(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("expected runtime error from nil WaitGroup")
			}
		}()
		var group *sync.WaitGroup
		group.Done()
	})
	t.Run("counter and waiters", func(t *testing.T) {
		for _, count := range []uint32{0, 1, 2, 3, 64, math.MaxInt32} {
			for waiters := uint32(0); waiters <= 64; waiters++ {
				wantCount, wantWaiters, wantReleased := int32(count)-1, waiters, uint32(0)
				var wantPanic any
				switch count {
				case 0:
					wantPanic = "sync: negative WaitGroup counter"
				case 1:
					wantWaiters, wantReleased = 0, waiters
				}
				next, remaining, released, panicked := sync.GoLeanWaitGroupDone(count, waiters)
				if next != wantCount || remaining != wantWaiters || released != wantReleased || panicked != wantPanic {
					t.Fatalf("count=%d waiters=%d: got count=%d waiters=%d released=%d panic=%v",
						count, waiters, next, remaining, released, panicked)
				}
			}
		}
	})
}
