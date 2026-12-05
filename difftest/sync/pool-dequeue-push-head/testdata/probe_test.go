package sync_test

import (
	"slices"
	"sync"
	"testing"
)

func TestGoLeanPoolDequeuePushHead(t *testing.T) {
	for _, head := range []uint32{0, 1, 0xfffffffe, 0xffffffff} {
		for _, capacity := range []int{1, 2, 4, 8} {
			for distance := uint32(0); distance <= uint32(capacity); distance++ {
				for _, occupied := range []bool{false, true} {
					for _, value := range []int{0, 7} {
						tail := head - distance
						wantOK := distance < uint32(capacity) && !occupied
						wantHead := head
						wantSlots := make([]int, capacity)
						index := head % uint32(capacity)
						if occupied {
							wantSlots[index] = 9
						}
						if wantOK {
							wantHead++
							wantSlots[index] = value
							if value == 0 {
								wantSlots[index] = 1
							}
						}
						ok, next, afterTail, slots := sync.GoLeanPoolDequeuePush(head, tail, capacity, occupied, value)
						if ok != wantOK || next != wantHead || afterTail != tail || !slices.Equal(slots, wantSlots) {
							t.Fatalf("head=%d tail=%d capacity=%d occupied=%t value=%d: got (%t, %d, %d, %v), want (%t, %d, %d, %v)",
								head, tail, capacity, occupied, value, ok, next, afterTail, slots, wantOK, wantHead, tail, wantSlots)
						}
					}
				}
			}
		}
	}
}
