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

func TestGoLeanSpanGeometry(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Fatal("span geometry fixture requires 64-bit uintptr")
	}
	classRows, ok := runtime.GoLeanSpanGeometryClassRows()
	if !ok || classRows == 0 {
		t.Fatalf("native allocator class geometry disagreed with division at row %d", classRows)
	}
	t.Logf("%d class-specific arithmetic checks", classRows)
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_SPAN_GEOMETRY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Base, Element, Multiplier, Pointer, Raw, Flag uint64
			Want                                          string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 60912 {
			t.Logf("%d direct native span geometry rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		values, noScan := runtime.GoLeanSpanGeometry(c.Base, c.Element, c.Multiplier, c.Pointer, c.Raw, c.Flag)
		var parts [7]string
		for j, n := range values {
			parts[j] = strconv.FormatUint(n, 10)
		}
		parts[6] = strconv.FormatBool(noScan)
		if got := strings.Join(parts[:], " "); got != c.Want {
			t.Fatalf("row %d: native %q, Lean %q", i, got, c.Want)
		}
	}
}
