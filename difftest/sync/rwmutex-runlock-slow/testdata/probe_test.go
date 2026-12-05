package sync_test

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestGoLeanRWMutexRUnlockSlow(t *testing.T) {
	const childEnv = "GOLEAN_RW_MUTEX_RUNLOCK_SLOW_FATAL"
	if child := os.Getenv(childEnv); child != "" {
		r, err := strconv.ParseInt(child, 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		sync.GoLeanRWMutexRUnlockSlow(int32(r), 1)
		t.Fatal("invalid reader count returned normally")
	}
	for _, r := range []int{-1, -(1 << 30) - 1} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGoLeanRWMutexRUnlockSlow$")
		cmd.Env = append(os.Environ(), childEnv+"="+strconv.Itoa(r))
		output, err := cmd.CombinedOutput()
		cancel()
		if err == nil || !strings.Contains(string(output), "fatal error: sync: RUnlock of unlocked RWMutex") {
			t.Fatalf("reader count %d: unexpected process result %v\n%s", r, err, output)
		}
	}

	file, err := os.Open(os.Getenv("GOLEAN_RW_MUTEX_RUNLOCK_SLOW_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var r, waiters, wantWait int32
		var wantRelease bool
		if _, err := fmt.Sscan(scanner.Text(), &r, &waiters, &wantWait, &wantRelease); err != nil {
			t.Fatal(err)
		}
		wait, permits := sync.GoLeanRWMutexRUnlockSlow(r, waiters)
		var wantPermits uint32
		if wantRelease {
			wantPermits = 1
		}
		if wait != wantWait || permits != wantPermits {
			t.Fatalf("r=%d waiters=%d: got count %d and %d permits, want %d and %d",
				r, waiters, wait, permits, wantWait, wantPermits)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
