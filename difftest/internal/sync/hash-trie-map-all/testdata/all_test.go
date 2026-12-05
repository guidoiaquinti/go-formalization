package sync_test

import (
	"internal/sync"
	"testing"
)

func TestGoLeanHashTrieAll(t *testing.T) {
	for _, initial := range []int{-1, 0} {
		var m sync.HashTrieMap[int, int]
		if initial == 0 {
			m.Store(1, initial)
		}
		iter := m.All()
		if !sync.GoLeanHashTrieInitialized(&m) {
			t.Fatal("All did not initialize the map before the first invocation")
		}
		check := func(want int) {
			t.Helper()
			visits := 0
			iter(func(key, value int) bool {
				visits++
				if key != 1 || value != want {
					t.Fatalf("iterator returned (%d, %d), want (1, %d)", key, value, want)
				}
				return true
			})
			wantVisits := 1
			if want == -1 {
				wantVisits = 0
			}
			if visits != wantVisits {
				t.Fatalf("iterator made %d visits, want %d", visits, wantVisits)
			}
		}
		check(initial)
		m.Store(1, 21)
		check(21)
		m.Store(1, 42)
		check(42)
		m.Clear()
		check(-1)
		m.Store(1, 63)
		check(63)
	}
}
