package sync_test

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestGoLeanWaitGroupWait(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("expected runtime error from nil WaitGroup")
			}
		}()
		var group *sync.WaitGroup
		group.Wait()
	})
	t.Run("controlled state", func(t *testing.T) {
		file, err := os.Open(os.Getenv("GOLEAN_WAITGROUP_WAIT_INPUT"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			var count, waiters uint32
			if _, err := fmt.Sscan(scanner.Text(), &count, &waiters); err != nil {
				t.Fatal(err)
			}
			wantState := uint64(count)<<32 | uint64(waiters)
			wantPermits := uint32(1)
			var wantPanic any
			if count != 0 {
				wantState++
				wantPermits = 0
				wantPanic = "sync: WaitGroup is reused before previous Wait has returned"
			}
			state, permits, panicked := sync.GoLeanWaitGroupWait(count, waiters)
			if state != wantState || permits != wantPermits || panicked != wantPanic {
				t.Fatalf("count=%d waiters=%d: got state=%#x permits=%d panic=%v, want state=%#x permits=%d panic=%v",
					count, waiters, state, permits, panicked, wantState, wantPermits, wantPanic)
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
	})
	for _, waiters := range []uint32{1, 2, 8} {
		t.Run(fmt.Sprint("completion with ", waiters, " waiters"), func(t *testing.T) {
			var group sync.WaitGroup
			group.Add(1)
			returned := make(chan any, waiters)
			for range waiters {
				go func() {
					defer func() { returned <- recover() }()
					group.Wait()
				}()
			}
			deadline := time.Now().Add(5 * time.Second)
			for sync.GoLeanWaitGroupWaiters(&group) != waiters {
				select {
				case outcome := <-returned:
					t.Fatalf("Wait returned before Done: %v", outcome)
				default:
				}
				if time.Now().After(deadline) {
					t.Fatal("waiters did not register")
				}
				runtime.Gosched()
			}
			group.Done()
			timeout := time.NewTimer(5 * time.Second)
			defer timeout.Stop()
			for range waiters {
				select {
				case outcome := <-returned:
					if outcome != nil {
						t.Fatalf("Wait panicked after Done: %v", outcome)
					}
				case <-timeout.C:
					t.Fatal("Wait did not return after Done")
				}
			}
		})
	}
}
