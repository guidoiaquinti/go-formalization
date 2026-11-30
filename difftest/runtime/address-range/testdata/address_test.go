package runtime_test

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanAddressRange(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Fatal("address range fixture requires 64-bit uintptr")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_ADDRESS_RANGE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			X, Y, Z, Offset uint64
			Want            string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 60512 {
			t.Logf("%d direct native address range rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		n, b, actualOffset := runtime.GoLeanAddressRange(c.X, c.Y, c.Z)
		if actualOffset != c.Offset {
			t.Fatalf("address range fixture offset %x differs from native %x", c.Offset, actualOffset)
		}
		got := fmt.Sprintf("%d %d %d %t %t %t %d %d %t", n[0], n[1], n[2], b[0], b[1], b[2], n[3], n[4], b[3])
		if got != c.Want {
			t.Fatalf("row %d: native %q, Lean %q", i, got, c.Want)
		}
	}
}
