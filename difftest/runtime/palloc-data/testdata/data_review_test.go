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

func TestGoLeanPallocDataReview(t *testing.T) {
	if strconv.IntSize != 64 || runtime.GoLeanPallocDataProfile() != 512 {
		t.Fatal("page bitmap fixture requires 64-bit words and 512 pages per chunk")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PALLOC_DATA_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Index, Count uint
			Scavenged    [8]uint64
			Words        [8]uint64
			Want         string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 7 {
			t.Logf("%d direct native palloc data rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		states := runtime.GoLeanPallocData(c.Words, c.Scavenged, c.Index, c.Count)
		var parts [2]string
		for j, state := range states {
			var words [16]string
			for k, word := range state {
				words[k] = strconv.FormatUint(word, 10)
			}
			parts[j] = strings.Join(words[:], ",")
		}
		if got := strings.Join(parts[:], "|"); got != c.Want {
			t.Fatalf("row %d: native %s, Lean %s", i, got, c.Want)
		}
	}
}
