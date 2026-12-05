package sync_test

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestGoLeanRWMutexUnlock(t *testing.T) {
	const childEnv = "GOLEAN_RW_MUTEX_UNLOCK_FATAL"
	if profile := os.Getenv(childEnv); profile != "" {
		var rw sync.RWMutex
		if profile == "read-locked" {
			rw.RLock()
		}
		rw.Unlock()
		t.Fatal("unlock without a writer returned normally")
	}
	t.Run("nil receiver", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("expected runtime error from nil RWMutex")
			}
		}()
		var rw *sync.RWMutex
		rw.Unlock()
	})
	t.Run("fatal without writer", func(t *testing.T) {
		for _, profile := range []string{"unlocked", "read-locked"} {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGoLeanRWMutexUnlock$")
			cmd.Env = append(os.Environ(), childEnv+"="+profile)
			output, err := cmd.CombinedOutput()
			cancel()
			if err == nil || !strings.Contains(string(output), "fatal error: sync: Unlock of unlocked RWMutex") {
				t.Fatalf("%s: unexpected process result %v\n%s", profile, err, output)
			}
		}
	})
	t.Run("writer release", func(t *testing.T) {
		for waiters := int32(0); waiters <= 64; waiters++ {
			next, permits, writerAvailable := sync.GoLeanRWMutexUnlock(waiters)
			if next != waiters || permits != uint32(waiters) || !writerAvailable {
				t.Fatalf("waiters %d: got count %d, permits %d, writer available %t", waiters, next, permits, writerAvailable)
			}
		}
	})
}
