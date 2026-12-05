package runtime_test

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func threadTrace(trace string) error {
	var group sync.WaitGroup
	var err error
	group.Go(func() { err = runThreadTrace(trace) })
	group.Wait()
	return err
}

func runThreadTrace(trace string) error {
	n, linked, clear, _ := runtime.GoLeanThreadLockSnapshot()
	if n != 0 || linked || !clear {
		return fmt.Errorf("dedicated goroutine began with a lock")
	}
	defer func() {
		// Restore any bounded outstanding public lock levels on failure.
		for range len(trace) {
			n, _, _, _ := runtime.GoLeanThreadLockSnapshot()
			if n == 0 {
				break
			}
			runtime.UnlockOSThread()
		}
	}()

	var depth uint32
	var owner int64
	for i, op := range trace {
		switch op {
		case 'L':
			runtime.LockOSThread()
			if depth == 0 {
				_, _, _, owner = runtime.GoLeanThreadLockSnapshot()
			}
			depth++
		case 'U':
			runtime.UnlockOSThread()
			if depth > 0 {
				depth--
			}
		}
		runtime.Gosched()
		n, linked, clear, thread := runtime.GoLeanThreadLockSnapshot()
		if n != depth || linked != (depth > 0) || clear != (depth == 0) || (depth > 0 && owner != thread) {
			return fmt.Errorf("%s step %d: depth=%d linked=%t clear=%t thread=%d want depth=%d owner=%d",
				trace, i, n, linked, clear, thread, depth, owner)
		}
	}
	if depth != 0 {
		return fmt.Errorf("trace %s leaves %d outstanding locks", trace, depth)
	}
	return nil
}

func TestGoLeanThreadLocks(t *testing.T) {
	for _, trace := range strings.Fields(os.Getenv("GOLEAN_RUNTIME_THREAD_TRACES")) {
		if err := threadTrace(trace); err != nil {
			t.Fatal(err)
		}
	}
}
