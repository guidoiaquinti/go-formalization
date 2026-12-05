package sync_test

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestGoLeanWaitGroupGo(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("expected runtime error from nil WaitGroup")
			}
		}()
		var group *sync.WaitGroup
		group.Go(func() {})
	})
	for _, exits := range []bool{false, true} {
		for initial := 0; initial <= 64; initial++ {
			probeWaitGroupGo(t, initial, exits)
		}
	}
}

func probeWaitGroupGo(t *testing.T, initial int, exits bool) {
	t.Helper()
	var group sync.WaitGroup
	group.Add(initial)
	started := make(chan int32, 1)
	resume := make(chan struct{})
	group.Go(func() {
		started <- sync.GoLeanWaitGroupGoCount(&group)
		<-resume
		if exits {
			runtime.Goexit()
		}
	})
	defer closeResumeIfOpen(resume)
	select {
	case active := <-started:
		if active != int32(initial+1) || sync.GoLeanWaitGroupGoCount(&group) != active {
			t.Fatalf("initial=%d goexit=%t: running count is %d", initial, exits, active)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("initial=%d goexit=%t: callback did not start", initial, exits)
	}
	close(resume)

	deadline := time.Now().Add(5 * time.Second)
	for {
		count := sync.GoLeanWaitGroupGoCount(&group)
		if count == int32(initial) {
			return
		}
		if count != int32(initial+1) || time.Now().After(deadline) {
			t.Fatalf("initial=%d goexit=%t: completed count is %d", initial, exits, count)
		}
		runtime.Gosched()
	}
}

func closeResumeIfOpen(resume chan struct{}) {
	select {
	case <-resume:
	default:
		close(resume)
	}
}
