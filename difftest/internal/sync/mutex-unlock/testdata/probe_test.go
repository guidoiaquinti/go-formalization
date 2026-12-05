package sync_test

import (
	"context"
	"internal/sync"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGoLeanInternalMutexUnlock(t *testing.T) {
	const env = "GOLEAN_INTERNAL_SYNC_MUTEX_UNLOCK_FATAL"
	if profile := os.Getenv(env); profile != "" {
		mode, text, _ := strings.Cut(profile, "/")
		word, err := strconv.ParseUint(text, 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		if mode == "slow" {
			sync.GoLeanMutexUnlockSlow(uint32(word))
		} else {
			sync.GoLeanMutexUnlock(uint32(word))
		}
		t.Fatal("unlock without a lock returned normally")
	}
	t.Run("nil receiver", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("expected runtime error from nil Mutex")
			}
		}()
		var mutex *sync.Mutex
		mutex.Unlock()
	})
	for _, profile := range []string{"unlock/0", "unlock/2", "slow/4294967295", "slow/1"} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGoLeanInternalMutexUnlock$")
		cmd.Env = append(os.Environ(), env+"="+profile)
		output, err := cmd.CombinedOutput()
		cancel()
		if err == nil || !strings.Contains(string(output), "fatal error: sync: unlock of unlocked mutex") {
			t.Fatalf("profile %s: unexpected process result %v\n%s", profile, err, output)
		}
	}
	for waiters := uint32(0); waiters <= 64; waiters++ {
		for _, flags := range []uint32{1, 3, 5} {
			// Starvation mode requires a waiting goroutine, represented here
			// by the waiter field at a stable synthetic snapshot.
			if flags == 5 && waiters == 0 {
				continue
			}
			old := waiters*8 + flags
			want, permits := old-1, uint32(0)
			switch {
			case flags == 5:
				permits = 1
			case flags == 1 && waiters > 0:
				want, permits = (waiters-1)*8+2, 1
			}
			got, gotPermits := sync.GoLeanMutexUnlock(old)
			if got != want || gotPermits != permits {
				t.Fatalf("state=%d: got (%d, %d), want (%d, %d)", old, got, gotPermits, want, permits)
			}
			got, gotPermits = sync.GoLeanMutexUnlockSlow(old - 1)
			if got != want || gotPermits != permits {
				t.Fatalf("slow state=%d: got (%d, %d), want (%d, %d)", old-1, got, gotPermits, want, permits)
			}
		}
	}
}
