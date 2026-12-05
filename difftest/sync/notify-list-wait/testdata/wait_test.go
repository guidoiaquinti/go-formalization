package sync_test

import (
	"math"
	"sync"
	"testing"
)

func TestGoLeanNotifyListWait(t *testing.T) {
	for _, start := range []uint32{0, math.MaxUint32} {
		for size := uint32(1); size <= 16; size++ {
			for ticket := range size {
				if !sync.GoLeanNotifyListWait(start, size, ticket) {
					t.Fatalf("start=%d size=%d ticket=%d: wait altered the notified list", start, size, ticket)
				}
			}
		}
	}
}
