package sync_test

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
)

func TestGoLeanRWMutexRLock(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("expected runtime error from nil RWMutex")
			}
		}()
		var rw *sync.RWMutex
		rw.RLock()
	})
	t.Run("reader count", func(t *testing.T) {
		file, err := os.Open(os.Getenv("GOLEAN_RW_MUTEX_RLOCK_INPUT"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			var count, wantCount int32
			var wantAcquire bool
			if _, err := fmt.Sscan(scanner.Text(), &count, &wantCount, &wantAcquire); err != nil {
				t.Fatal(err)
			}
			next, acquire := sync.GoLeanRWMutexRLock(count)
			if next != wantCount || acquire != wantAcquire {
				t.Fatalf("count %d: got (%d, %t), want (%d, %t)", count, next, acquire, wantCount, wantAcquire)
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
	})
}
