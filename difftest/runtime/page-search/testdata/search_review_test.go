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

func TestGoLeanPageSearchReview(t *testing.T) {
	pages, packed := runtime.GoLeanPageSearchProfile()
	if strconv.IntSize != 64 || pages != 512 || packed != 21 {
		t.Fatal("page search fixture requires 512 pages per chunk and 21-bit fields on 64-bit")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PAGE_SEARCH_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Need, Start uint
			Words       [8]uint64
			Want        string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 9 {
			t.Logf("%d direct native page search rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		values := runtime.GoLeanPageSearch(c.Words, c.Need, c.Start)
		var fields [9]string
		for j, value := range values {
			fields[j] = strconv.FormatUint(value, 10)
		}
		if got := strings.Join(fields[:], " "); got != c.Want {
			t.Fatalf("row %d: native %s, Lean %s", i, got, c.Want)
		}
	}
}
