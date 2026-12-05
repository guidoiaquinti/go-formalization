package sync_test

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestGoLeanRWMutexRUnlock(t *testing.T) {
	const childEnv = "GOLEAN_RW_MUTEX_RUNLOCK_FATAL"
	if child := os.Getenv(childEnv); child != "" {
		count, err := strconv.ParseInt(child, 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		sync.GoLeanRWMutexRUnlock(int32(count))
		t.Fatal("invalid reader count returned normally")
	}
	t.Run("nil receiver", func(t *testing.T) {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("expected runtime error from nil RWMutex")
			}
		}()
		var rw *sync.RWMutex
		rw.RUnlock()
	})
	t.Run("fatal slow paths", func(t *testing.T) {
		for _, count := range []int{0, -(1 << 30)} {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGoLeanRWMutexRUnlock$")
			cmd.Env = append(os.Environ(), childEnv+"="+strconv.Itoa(count))
			output, err := cmd.CombinedOutput()
			cancel()
			if err == nil || !strings.Contains(string(output), "fatal error: sync: RUnlock of unlocked RWMutex") {
				t.Fatalf("count %d: unexpected process result %v\n%s", count, err, output)
			}
		}
	})
	t.Run("reader count", func(t *testing.T) {
		file, err := os.Open(os.Getenv("GOLEAN_RW_MUTEX_RUNLOCK_INPUT"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			var count, wantCount int32
			var slow bool
			if _, err := fmt.Sscan(scanner.Text(), &count, &wantCount, &slow); err != nil {
				t.Fatal(err)
			}
			wantWait, wantSem := int32(1), uint32(0)
			if slow {
				wantWait, wantSem = 0, 1
			}
			next, wait, sem := sync.GoLeanRWMutexRUnlock(count)
			if next != wantCount || wait != wantWait || sem != wantSem {
				t.Fatalf("count %d: got (%d, %d, %d), want (%d, %d, %d)", count, next, wait, sem, wantCount, wantWait, wantSem)
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
	})
}
