package runtime_test

import (
	"bufio"
	"encoding/gob"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanAtomicOffAddr(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Fatal("atomic offset address fixture requires 64-bit words")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_ATOMIC_OFFADDR"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Raw, Delta, Expected, Offset uint64
			Want                         string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 60512 {
			t.Logf("%d direct native atomic offset address rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		values, marked, offset := runtime.GoLeanAtomicOffAddr(c.Raw, c.Delta, c.Expected)
		if c.Offset != offset {
			t.Fatalf("fixture arena offset %x differs from native %x", c.Offset, offset)
		}
		var parts [6]string
		for j, n := range values {
			parts[j] = strconv.FormatUint(n, 10)
		}
		parts[5] = strconv.FormatBool(marked)
		if got := strings.Join(parts[:], " "); got != c.Want {
			t.Fatalf("row %d: native %q, Lean %q", i, got, c.Want)
		}
	}
}
