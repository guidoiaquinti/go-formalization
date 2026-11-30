package runtime_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanAddressRangeIndependent(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_ADDRESS_RANGE_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	wantRows := 9
	if runtime.GOARCH == "amd64" {
		wantRows = 3
	}
	for i := 0; ; i++ {
		var c struct {
			X, Y, Z uint64
			Offset  uint64
			Want    string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i == wantRows {
				return
			}
			t.Fatalf("row %d: %v", i, err)
		}
		n, b, offset := runtime.GoLeanAddressRange(c.X, c.Y, c.Z)
		if offset != c.Offset {
			t.Fatalf("row %d: got native offset %#x, want %#x", i, offset, c.Offset)
		}
		got := fmt.Sprintf("%d %d %d %t %t %t %d %d %t", n[0], n[1], n[2], b[0], b[1], b[2], n[3], n[4], b[3])
		if got != c.Want {
			t.Fatalf("row %d: got %q, want %q", i, got, c.Want)
		}
	}
}
