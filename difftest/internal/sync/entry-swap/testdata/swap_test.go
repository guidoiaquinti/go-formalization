package sync_test

import (
	"internal/sync"
	"testing"
)

func TestGoLeanEntrySwap(t *testing.T) {
	for size := 1; size <= 4; size++ {
		for key := range 5 {
			for _, value := range []int{0, -1} {
				for mode := range 6 {
					if !sync.GoLeanEntrySwap(size, key, value, mode) {
						t.Fatalf("entry update size=%d key=%d value=%d mode=%d: unexpected result or chain", size, key, value, mode)
					}
				}
			}
		}
	}
}
