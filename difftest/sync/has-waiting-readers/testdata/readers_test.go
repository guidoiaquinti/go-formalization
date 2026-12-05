package sync_test

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sync"
	"testing"
)

func TestGoLeanHasWaitingReaders(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_WAITING_READERS_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	for row := 0; ; row++ {
		var count int32
		var want bool
		if n, err := fmt.Fscan(input, &count, &want); err != nil {
			if n == 0 && err == io.EOF && row > 0 {
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		if got := sync.GoLeanHasWaitingReaders(count); got != want {
			t.Fatalf("reader count %d: Go returned %t, want %t", count, got, want)
		}
	}
}
