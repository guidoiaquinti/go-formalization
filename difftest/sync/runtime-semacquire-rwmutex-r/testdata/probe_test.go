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

type rwMutexSemaProfile struct {
	reason  string
	acquire func(*uint32, bool, int)
	frame   string
}

func TestGoLeanRuntimeSemacquireRWMutexAdapters(t *testing.T) {
	profiles := []rwMutexSemaProfile{
		{"sync.RWMutex.RLock", sync.GoLeanRuntimeSemacquireRWMutexR, "sync.GoLeanRuntimeSemacquireRWMutexR"},
		{"sync.RWMutex.Lock", sync.GoLeanRuntimeSemacquireRWMutex, "sync.GoLeanRuntimeSemacquireRWMutex"},
	}
	file, err := os.Open(os.Getenv("GOLEAN_RUNTIME_SEMACQUIRE_RWMUTEX_R_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var n uint32
		var lifo bool
		var skipframes int
		if _, err := fmt.Sscan(scanner.Text(), &n, &lifo, &skipframes); err != nil {
			t.Fatal(err)
		}
		for _, profile := range profiles {
			count := n
			profile.acquire(&count, lifo, skipframes)
			if want := n - 1; count != want {
				t.Fatalf("%s acquire(%d, %t, %d) left %d permits, want %d", profile.reason, n, lifo, skipframes, count, want)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}

	for _, profile := range profiles {
		for _, lifo := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/lifo=%t", profile.reason, lifo), func(t *testing.T) {
				probeRWMutexSemaOrder(t, profile, lifo)
			})
		}
	}
}

func probeRWMutexSemaOrder(t *testing.T, profile rwMutexSemaProfile, lifo bool) {
	t.Helper()
	var count uint32
	const workers = 3
	results := make(chan int, workers)
	for i := range workers {
		go func() {
			profile.acquire(&count, lifo, i)
			results <- i
		}()
		if !waitForRWMutexSemaPark(profile, i+1) {
			for range i + 1 {
				sync.GoLeanRuntimeSemacquireRWMutexRelease(&count)
			}
			t.Fatalf("expected %d live waiters parked with %s reason", i+1, profile.reason)
		}
	}
	for i := range workers {
		want := i
		if lifo {
			want = workers - 1 - i
		}
		sync.GoLeanRuntimeSemacquireRWMutexRelease(&count)
		select {
		case got := <-results:
			if got != want {
				t.Errorf("release %d woke waiter %d, want %d", i, got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("acquire did not return after release")
		}
	}
	if count != 0 {
		t.Fatalf("all acquires completed with %d permits left, want 0", count)
	}
}

func waitForRWMutexSemaPark(profile rwMutexSemaProfile, want int) bool {
	deadline := time.Now().Add(5 * time.Second)
	stack := make([]byte, 32<<10)
	for time.Now().Before(deadline) {
		n := runtime.Stack(stack, true)
		if n == len(stack) {
			stack = make([]byte, len(stack)*2)
			continue
		}
		parked := 0
		for _, trace := range strings.Split(string(stack[:n]), "\n\n") {
			head, _, _ := strings.Cut(trace, "\n")
			if strings.HasSuffix(head, "["+profile.reason+"]:") && strings.Contains(trace, "\n"+profile.frame+"(") {
				parked++
			}
		}
		if parked == want {
			return true
		}
		runtime.Gosched()
	}
	return false
}
