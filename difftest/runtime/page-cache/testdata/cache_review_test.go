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

func TestGoLeanPageCacheReview(t *testing.T) {
	bytes, pages := runtime.GoLeanPageCacheProfile()
	if strconv.IntSize != 64 || bytes != 8192 || pages != 64 {
		t.Fatal("page cache fixture requires 64 8-KiB pages on a 64-bit runtime")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PAGE_CACHE_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Base, Free, Scavenged, Pages uint64
			Want                         string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 9 {
			t.Logf("%d direct native page cache rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		empty, returned := runtime.GoLeanPageCache(c.Base, c.Free, c.Scavenged, c.Pages)
		parts := []string{strconv.FormatBool(empty)}
		for _, result := range returned {
			var fields [5]string
			for j, n := range result {
				fields[j] = strconv.FormatUint(n, 10)
			}
			parts = append(parts, strings.Join(fields[:], ":"))
		}
		if got := strings.Join(parts, "|"); got != c.Want {
			t.Fatalf("row %d: native %q, Lean %q", i, got, c.Want)
		}
	}
}
