package runtime_test

import (
	"encoding/gob"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanPackedPageSummaryReview(t *testing.T) {
	if runtime.GoLeanPackedPageSummaryProfile() != 21 {
		t.Fatal("review requires 21-bit packed fields")
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PACKED_PAGE_SUMMARY_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Start, Max, End, Raw uint64
			Want                 [7]uint64
		}
		err := decoder.Decode(&c)
		if err == io.EOF && i > 0 {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if got := runtime.GoLeanPackedPageSummary(c.Start, c.Max, c.End, c.Raw); got != c.Want {
			t.Fatalf("row %d: pinned runtime %v, literal %v", i, got, c.Want)
		}
	}
}
