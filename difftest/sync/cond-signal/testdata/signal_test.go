package sync_test

import (
	"math"
	"sync"
	"testing"
)

func TestGoLeanCondSignal(t *testing.T) {
	for pending := range uint32(17) {
		for _, start := range []uint32{0, math.MaxUint32} {
			for _, copied := range []bool{false, true} {
				for _, broadcast := range []bool{false, true} {
					want := pending
					var wantPanic any
					if copied {
						wantPanic = "sync.Cond is copied"
					} else if broadcast {
						want = 0
					} else if pending != 0 {
						want--
					}
					got, raised := sync.GoLeanCondSignal(pending, start, copied, broadcast)
					if got != want || raised != wantPanic {
						t.Fatalf("pending=%d start=%d copied=%t broadcast=%t: got (%d, %v), want (%d, %v)",
							pending, start, copied, broadcast, got, raised, want, wantPanic)
					}
				}
			}
		}
	}
}
