package sync_test

import (
	"sync"
	"testing"
)

func TestGoLeanCondWait(t *testing.T) {
	profiles := []struct {
		registered, notified uint32
		calls                string
		panicValue           any
	}{
		{1, 1, "unlock lock", nil},
		{1, 0, "unlock", "unlock failed"},
		{1, 1, "unlock lock", "lock failed"},
		{0, 0, "", "sync.Cond is copied"},
	}
	for i, want := range profiles {
		registered, notified, calls, raised := sync.GoLeanCondWait(i)
		if registered != want.registered || notified != want.notified || calls != want.calls || raised != want.panicValue {
			t.Fatalf("profile %d: got (%d, %d, %q, %v), want %+v", i, registered, notified, calls, raised, want)
		}
	}
}
