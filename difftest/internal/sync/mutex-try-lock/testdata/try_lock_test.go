package sync_test

import (
	"encoding/gob"
	"internal/sync"
	"os"
	"testing"
)

func TestGoLeanInternalTryLock(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_MUTEX_STATE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var states []uint32
	if err := gob.NewDecoder(file).Decode(&states); err != nil {
		t.Fatal(err)
	}
	for _, state := range states {
		want := state&5 == 0
		next := state
		if want {
			next |= 1
		}
		if got, stateAfter, sema := sync.GoLeanTryLockState(state, 42); got != want || stateAfter != next || sema != 42 {
			t.Fatalf("state %#08x: got (%t, %#08x, %d), want (%t, %#08x, 42)",
				state, got, stateAfter, sema, want, next)
		}
	}
}
