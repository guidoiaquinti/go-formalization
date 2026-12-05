package sync_test

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sync"
	"testing"
)

func TestGoLeanPoolGetSlow(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_POOL_GET_SLOW_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	for row := 0; ; row++ {
		var pid, a, b, size, c, d, private, want int
		var cleared, exhausted bool
		n, err := fmt.Fscan(input, &pid, &a, &b, &size, &c, &d, &private, &want, &cleared, &exhausted)
		if n == 0 && err == io.EOF && row > 0 {
			return
		}
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		got, gotCleared, gotExhausted := sync.GoLeanPoolGetSlow(pid, a, b, size, c, d, private)
		if got != want || gotCleared != cleared || gotExhausted != exhausted {
			t.Fatalf("row %d, P=%d primary=[%d %d] victim size=%d slots=[%d %d] private=%d: got (%d %t %t), want (%d %t %t)",
				row, pid, a, b, size, c, d, private, got, gotCleared, gotExhausted, want, cleared, exhausted)
		}
	}
}
