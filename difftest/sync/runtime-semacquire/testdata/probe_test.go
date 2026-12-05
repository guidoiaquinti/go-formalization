package sync_test

import (
	"bufio"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestGoLeanRuntimeSemacquire(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RUNTIME_SEMACQUIRE_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		n, err := strconv.ParseUint(scanner.Text(), 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		count := uint32(n)
		sync.GoLeanRuntimeSemacquire(&count)
		if want := uint32(n) - 1; count != want {
			t.Fatalf("acquire(%d) left %d permits, want %d", n, count, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}

	var count uint32
	started, returned := make(chan struct{}), make(chan struct{})
	go func() {
		close(started)
		sync.GoLeanRuntimeSemacquire(&count)
		close(returned)
	}()
	<-started
	select {
	case <-returned:
		t.Fatal("acquire returned without a permit")
	default:
	}
	sync.GoLeanRuntimeSemacquireRelease(&count)
	select {
	case <-returned:
		if count != 0 {
			t.Fatalf("acquire left %d permits after release, want 0", count)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("acquire did not return after release")
	}
}
