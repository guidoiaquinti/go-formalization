package sync_test

import (
	"internal/sync"
	"testing"
)

func TestGoLeanHashTrieStore(t *testing.T) {
	for subset := range 16 {
		for target := range 4 {
			var want [4]int
			for key := range want {
				if subset&(1<<key) != 0 {
					want[key] = 10 + key
				}
			}
			want[target] = -1
			for hashProfile := range 3 {
				for operation := range 9 {
					got, previous, loaded := sync.GoLeanHashTrieStore(subset, target, hashProfile, operation)
					present := subset&(1<<target) != 0
					wantLoaded := (operation > 0 && operation < 4 || operation == 5 || operation == 7) && present
					wantPrevious := 0
					if wantLoaded && operation < 4 {
						wantPrevious = 10 + target
					}
					wantState := want
					if operation == 2 {
						if wantLoaded {
							wantState[target] = wantPrevious
						} else {
							wantPrevious = -1
						}
					}
					if operation >= 3 && operation <= 6 {
						wantState[target] = 0
						if operation == 6 && present {
							wantState[target] = 10 + target
						}
					}
					if operation >= 7 && !wantLoaded {
						wantState[target] = 0
						if present {
							wantState[target] = 10 + target
						}
					}
					if got != wantState || loaded != wantLoaded || previous != wantPrevious {
						t.Fatalf("subset=%04b target=%d hash profile=%d operation=%d: got (%v, %d, %t), want (%v, %d, %t)",
							subset, target, hashProfile, operation, got, previous, loaded, wantState, wantPrevious, wantLoaded)
					}
				}
			}
		}
	}
}
