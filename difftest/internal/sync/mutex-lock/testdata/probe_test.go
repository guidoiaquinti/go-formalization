package sync_test

import (
	"internal/sync"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestGoLeanInternalMutexLock(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("expected runtime error from nil Mutex")
			}
		}()
		var mutex *sync.Mutex
		mutex.Lock()
	})
	t.Run("zero state", func(t *testing.T) {
		if got := sync.GoLeanMutexLockStable(0); got != 1 {
			t.Fatalf("zero state became %d, want 1", got)
		}
	})
	t.Run("unlocked with woken flag", func(t *testing.T) {
		if got := sync.GoLeanMutexLockStable(2); got != 3 {
			t.Fatalf("woken state became %d, want 3", got)
		}
	})
	t.Run("held mutex", func(t *testing.T) {
		var mutex sync.Mutex
		mutex.Lock()
		acquired := make(chan struct{})
		go func() {
			mutex.Lock()
			mutex.Unlock()
			close(acquired)
		}()
		deadline := time.Now().Add(5 * time.Second)
		stack := make([]byte, 32<<10)
		parked := false
		for time.Now().Before(deadline) {
			n := runtime.Stack(stack, true)
			if n == len(stack) {
				stack = make([]byte, len(stack)*2)
				continue
			}
			for _, trace := range strings.Split(string(stack[:n]), "\n\n") {
				head, _, _ := strings.Cut(trace, "\n")
				if strings.HasSuffix(head, "[sync.Mutex.Lock]:") && strings.Contains(trace, "\ninternal/sync.(*Mutex).lockSlow(") {
					parked = true
					break
				}
			}
			if parked {
				break
			}
			runtime.Gosched()
		}
		mutex.Unlock()
		select {
		case <-acquired:
			if !parked {
				t.Fatal("contending Lock did not reach the parked slow path while the mutex was held")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("contending Lock did not acquire the mutex after Unlock")
		}
	})
}
