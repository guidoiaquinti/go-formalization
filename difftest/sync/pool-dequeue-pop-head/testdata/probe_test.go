package sync_test

import (
	"sync"
	"testing"
)

func TestGoLeanPoolDequeuePop(t *testing.T) {
	t.Run("head", func(t *testing.T) { checkPop(t, false) })
	t.Run("tail", func(t *testing.T) { checkPop(t, true) })
}

func checkPop(t *testing.T, fromTail bool) {
	t.Helper()
	for _, head := range []uint32{0, 1, 0xfffffffe, 0xffffffff} {
		for _, capacity := range []int{1, 2, 4, 8} {
			for distance := uint32(0); distance <= uint32(capacity); distance++ {
				for _, nilPayload := range []bool{false, true} {
					tail := head - distance
					wantOK := distance != 0
					wantHead, wantTail := head, tail
					var want any
					if wantOK {
						if fromTail {
							wantTail++
						} else {
							wantHead--
						}
						if !nilPayload {
							want = 7
						}
					}
					ok, next, afterTail, value, slotsOK := sync.GoLeanPoolDequeuePop(head, tail, capacity, nilPayload, fromTail)
					if ok != wantOK || next != wantHead || afterTail != wantTail || value != want || !slotsOK {
						t.Fatalf("head=%d tail=%d capacity=%d nil=%t: got (%t, %d, %d, %v, slotsOK=%t), want (%t, %d, %d, %v, true)",
							head, tail, capacity, nilPayload, ok, next, afterTail, value, slotsOK, wantOK, wantHead, wantTail, want)
					}
				}
			}
		}
	}
}
