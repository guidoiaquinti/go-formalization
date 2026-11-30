package runtime_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanAtomicOffAddrIndependent(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ATOMIC_OFFADDR_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c struct {
			Raw, Delta, Expected, Offset uint64
			Want                         string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row == 9 {
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		result, marked, offset := runtime.GoLeanAtomicOffAddr(c.Raw, c.Delta, c.Expected)
		if offset != c.Offset {
			t.Fatalf("row %d: native arena offset %x, expected %x", row, offset, c.Offset)
		}
		got := fmt.Sprintf("%d %d %d %d %d %t", result[0], result[1], result[2], result[3], result[4], marked)
		if got != c.Want {
			t.Fatalf("row %d: native %q, expected %q", row, got, c.Want)
		}
	}
}
