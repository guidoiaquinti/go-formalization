package sync_test

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
)

func TestGoLeanWaitGroupAdd(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("expected runtime error from nil WaitGroup")
			}
		}()
		var group *sync.WaitGroup
		group.Add(0)
	})
	t.Run("counter and waiters", func(t *testing.T) {
		file, err := os.Open(os.Getenv("GOLEAN_WAITGROUP_ADD_INPUT"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			var count, wantCount int32
			var waiters, wantWaiters, wantReleased uint32
			var delta int
			var outcome string
			if _, err := fmt.Sscan(scanner.Text(), &count, &waiters, &delta, &outcome, &wantCount, &wantWaiters, &wantReleased); err != nil {
				t.Fatal(err)
			}
			var wantPanic any
			switch outcome {
			case "negative":
				wantPanic = "sync: negative WaitGroup counter"
			case "misuse":
				wantPanic = "sync: WaitGroup misuse: Add called concurrently with Wait"
			case "done":
			default:
				t.Fatalf("unexpected outcome %q", outcome)
			}
			next, remaining, released, panicked := sync.GoLeanWaitGroupAdd(count, waiters, delta)
			if next != wantCount || remaining != wantWaiters || released != wantReleased || panicked != wantPanic {
				t.Fatalf("count=%d waiters=%d delta=%d: got count=%d waiters=%d releases=%d panic=%v, want %s",
					count, waiters, delta, next, remaining, released, panicked, outcome)
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
	})
}
