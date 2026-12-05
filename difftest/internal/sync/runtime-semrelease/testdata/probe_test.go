package sync_test

import (
	"bufio"
	"fmt"
	"internal/sync"
	"os"
	"testing"
)

func TestGoLeanInternalRuntimeSemrelease(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RUNTIME_SEMRELEASE_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var count uint32
		var handoff bool
		var skipframes int
		if _, err := fmt.Sscan(scanner.Text(), &count, &handoff, &skipframes); err != nil {
			t.Fatal(err)
		}
		if got, want := sync.GoLeanRuntimeSemrelease(count, handoff, skipframes), count+1; got != want {
			t.Fatalf("release(%d, %t, %d) left %d permits, want %d", count, handoff, skipframes, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
