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

func TestGoLeanPageBits(t *testing.T) {
	testGoLeanPageBits(t, 60768)
}

func testGoLeanPageBits(t *testing.T, rows int) {
	t.Helper()
	if strconv.IntSize != 64 || runtime.GoLeanPageBitsProfile() != 512 {
		t.Fatal("page bitmap fixture requires 64-bit words and 512 pages per chunk")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PAGE_BITS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Index, Count uint
			Mask         uint64
			Words        [8]uint64
			Want         string
		}
		if err := dec.Decode(&c); err == io.EOF && i == rows {
			t.Logf("%d direct native page bitmap rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		values, states := runtime.GoLeanPageBits(c.Words, c.Index, c.Count, c.Mask)
		var buf strings.Builder
		for j, value := range values {
			if j > 0 {
				buf.WriteByte('|')
			}
			buf.WriteString(strconv.FormatUint(value, 10))
		}
		for _, state := range states {
			buf.WriteByte('|')
			for j, word := range state {
				if j > 0 {
					buf.WriteByte(',')
				}
				buf.WriteString(strconv.FormatUint(word, 10))
			}
		}
		if got := buf.String(); got != c.Want {
			t.Fatalf("row %d: native %s, Lean %s", i, got, c.Want)
		}
	}
}
