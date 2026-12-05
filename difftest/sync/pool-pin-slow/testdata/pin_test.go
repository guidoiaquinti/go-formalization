package sync_test

import (
	"runtime"
	"runtime/debug"
	"sync"
	"testing"
)

func TestGoLeanPoolPinSlow(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	for _, profile := range []struct {
		name      string
		size      uintptr
		hasLocal  bool
		allocated bool
		added     bool
	}{
		{"reuse", 1, true, false, false},
		{"first allocation", 0, false, true, true},
		{"replacement", 0, true, true, false},
	} {
		allocated, added, size, pid, selected := sync.GoLeanPoolPinSlow(profile.size, profile.hasLocal)
		if allocated != profile.allocated || added != profile.added || size != 1 || pid != 0 || !selected {
			t.Fatalf("%s: got allocated=%t registered=%t size=%d P=%d selected=%t",
				profile.name, allocated, added, size, pid, selected)
		}
	}
}
