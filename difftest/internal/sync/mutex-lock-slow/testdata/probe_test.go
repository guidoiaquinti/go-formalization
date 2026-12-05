package sync_test

import (
	"fmt"
	"internal/sync"
	"runtime"
	"testing"
	"time"
)

func TestGoLeanInternalMutexLockSlow(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	for _, state := range []int32{0, 2, 8, 10} {
		m := sync.GoLeanNewMutexLockSlow(state)
		sync.GoLeanMutexLockSlow(m)
		if got := sync.GoLeanMutexLockSlowState(m); got != state|1 {
			t.Fatalf("initial=%d: acquired state=%d, want %d", state, got, state|1)
		}
	}
	for _, profile := range []struct {
		initial, queued int32
	}{{1, 9}, {4, 12}} {
		t.Run(fmt.Sprint(profile.initial), func(t *testing.T) {
			m := sync.GoLeanNewMutexLockSlow(profile.initial)
			returned := make(chan int32, 1)
			go func() {
				sync.GoLeanMutexLockSlow(m)
				returned <- sync.GoLeanMutexLockSlowState(m)
			}()
			deadline := time.Now().Add(5 * time.Second)
			for sync.GoLeanMutexLockSlowState(m) != profile.queued {
				select {
				case state := <-returned:
					t.Fatalf("lockSlow returned before release with state %d", state)
				default:
				}
				if time.Now().After(deadline) {
					t.Fatalf("waiter did not register, state %d", sync.GoLeanMutexLockSlowState(m))
				}
				runtime.Gosched()
			}
			if profile.initial == 4 {
				sync.GoLeanMutexLockSlowHandoff(m)
			} else {
				m.Unlock()
			}
			select {
			case state := <-returned:
				if state != 1 {
					t.Fatalf("acquired state=%d, want 1", state)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("lockSlow did not return after release")
			}
		})
	}
}
