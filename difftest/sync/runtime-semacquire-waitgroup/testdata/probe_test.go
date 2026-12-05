package sync_test

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestGoLeanRuntimeSemacquireWaitGroup(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RUNTIME_SEMACQUIRE_WAITGROUP_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var n uint32
		var durable bool
		if _, err := fmt.Sscan(scanner.Text(), &n, &durable); err != nil {
			t.Fatal(err)
		}
		count := n
		sync.GoLeanRuntimeSemacquireWaitGroup(&count, durable)
		if want := n - 1; count != want {
			t.Fatalf("acquire(%d, %t) left %d permits, want %d", n, durable, count, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}

	for _, profile := range []struct {
		durable bool
		reason  string
	}{{false, "sync.WaitGroup.Wait"}, {true, "sync.WaitGroup.Wait (durable)"}} {
		t.Run(profile.reason, func(t *testing.T) {
			var count uint32
			returned := make(chan struct{})
			go func() {
				sync.GoLeanRuntimeSemacquireWaitGroup(&count, profile.durable)
				close(returned)
			}()
			// Observe the reason in the actual parked goroutine before releasing it.
			reason := "[" + profile.reason + "]:"
			deadline := time.Now().Add(5 * time.Second)
			stack := make([]byte, 32<<10)
			for {
				n := runtime.Stack(stack, true)
				if n == len(stack) {
					stack = make([]byte, len(stack)*2)
					continue
				}
				parked := false
				for _, trace := range strings.Split(string(stack[:n]), "\n\n") {
					head, _, _ := strings.Cut(trace, "\n")
					if strings.HasSuffix(head, reason) && strings.Contains(trace, "\nsync.GoLeanRuntimeSemacquireWaitGroup(") {
						parked = true
						break
					}
				}
				if parked {
					break
				}
				select {
				case <-returned:
					t.Fatal("acquire returned without a permit")
				default:
				}
				if time.Now().After(deadline) {
					// Even a mutated wait reason must not leave the goroutine parked.
					sync.GoLeanRuntimeSemacquireWaitGroupRelease(&count)
					t.Fatalf("acquirer did not park with reason %q", profile.reason)
				}
				runtime.Gosched()
			}
			sync.GoLeanRuntimeSemacquireWaitGroupRelease(&count)
			select {
			case <-returned:
				if count != 0 {
					t.Fatalf("acquire left %d permits after release, want 0", count)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("acquire did not return after release")
			}
		})
	}
}
