package sync_test

import (
	"runtime"
	"sync"
	"testing"
)

func TestGoLeanRWMutexLock(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("expected runtime error from nil RWMutex")
			}
		}()
		var rw *sync.RWMutex
		rw.Lock()
	})
	t.Run("reader bookkeeping", func(t *testing.T) {
		for active := int32(0); active <= 64; active++ {
			for early := int32(0); early <= active; early++ {
				count, wait, acquired, writerHeld := sync.GoLeanRWMutexLock(active, early)
				if count != active-(1<<30) || wait != active-early || acquired != (active != early) || !writerHeld {
					t.Fatalf("active=%d early=%d: count=%d wait=%d acquired=%t writer held=%t",
						active, early, count, wait, acquired, writerHeld)
				}
			}
		}
	})
}
