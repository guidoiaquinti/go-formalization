package sync_test

import (
	"internal/sync"
	"math"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestGoLeanRuntimeCanSpin(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	for _, iteration := range []int{math.MinInt, -1, 0, 3, 4, 5, math.MaxInt} {
		if sync.GoLeanRuntimeCanSpin(iteration) {
			t.Fatalf("iteration %d: spinning allowed with GOMAXPROCS=1", iteration)
		}
	}

	runtime.GOMAXPROCS(2)
	for _, iteration := range []int{4, 5, math.MaxInt} {
		if sync.GoLeanRuntimeCanSpin(iteration) {
			t.Fatalf("iteration %d: spinning allowed at or above the limit", iteration)
		}
	}
	if runtime.NumCPU() < 2 {
		t.Log("eligible profile omitted because this host has one available CPU")
		return
	}
	var stop atomic.Bool
	started, finished := make(chan struct{}), make(chan struct{})
	go func() {
		close(started)
		for !stop.Load() {
		}
		close(finished)
	}()
	defer func() {
		stop.Store(true)
		<-finished
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("second P did not start work")
	}
	deadline := time.Now().Add(5 * time.Second)
	for !sync.GoLeanRuntimeCanSpin(3) {
		if time.Now().After(deadline) {
			t.Fatal("eligible spin not observed while both Ps had work")
		}
		runtime.Gosched()
	}
}
