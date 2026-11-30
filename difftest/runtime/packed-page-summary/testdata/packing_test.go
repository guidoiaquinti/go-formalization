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

func TestGoLeanPackedPageSummary(t *testing.T) {
	if strconv.IntSize != 64 || runtime.GoLeanPackedPageSummaryProfile() != 21 {
		t.Fatal("packed summary fixture requires a 64-bit runtime with 21-bit summary fields")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PACKED_PAGE_SUMMARY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Start, Max, End, Raw uint64
			Want                 string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 61728 {
			t.Logf("%d direct native packed summary rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var parts [7]string
		for j, n := range runtime.GoLeanPackedPageSummary(c.Start, c.Max, c.End, c.Raw) {
			parts[j] = strconv.FormatUint(n, 10)
		}
		if got := strings.Join(parts[:], " "); got != c.Want {
			t.Fatalf("row %d: native %q, Lean %q", i, got, c.Want)
		}
	}
}
