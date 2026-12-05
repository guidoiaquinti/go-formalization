package sync_test

import (
	"bufio"
	"os"
	"strconv"
	"sync"
	"testing"
)

func TestGoLeanRuntimeRandn(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RUNTIME_RANDN_INPUT"))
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
		bound := uint32(n)
		got := sync.GoLeanRuntimeRandn(bound)
		if (bound == 0 && got != 0) || (bound != 0 && got >= bound) {
			t.Fatalf("runtime_randn(%d) returned %d outside its expected range", bound, got)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
