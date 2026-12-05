package sync_test

import (
	"runtime"
	"runtime/debug"
	"sync"
	"testing"
)

func TestGoLeanPoolCleanup(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	var overlap, expire, promote, untouched sync.Pool
	overlap.Put(7)
	expire.Put(8)
	runtime.GC()
	local, victim, localSize, victimSize, old, current := sync.GoLeanPoolCacheState(&overlap)
	if local != nil || localSize != 0 || victim != 7 || victimSize != 1 || !old || current {
		t.Fatalf("first explicit GC: local=%v victim=%v localSize=%d victimSize=%d old=%t current=%t",
			local, victim, localSize, victimSize, old, current)
	}
	overlap.Put(9)
	promote.Put(10)

	runtime.GC()
	for _, profile := range []struct {
		name   string
		pool   *sync.Pool
		victim any
		size   uintptr
		old    bool
	}{
		{"unregistered", &untouched, nil, 0, false},
		{"old only", &expire, nil, 0, false},
		{"current only", &promote, 10, 1, true},
		{"old and current", &overlap, 9, 1, true},
	} {
		local, victim, localSize, victimSize, old, current := sync.GoLeanPoolCacheState(profile.pool)
		if local != nil || victim != profile.victim || localSize != 0 || victimSize != profile.size || old != profile.old || current {
			t.Fatalf("%s: local=%v victim=%v localSize=%d victimSize=%d old=%t current=%t",
				profile.name, local, victim, localSize, victimSize, old, current)
		}
	}
}
