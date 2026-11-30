package runtime_test

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTimeHistogram(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_TIME_HISTOGRAM"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	input := gob.NewDecoder(f)
	var wantBoundaries string
	if err := input.Decode(&wantBoundaries); err != nil {
		t.Fatal(err)
	}
	pos, neg, values := runtime.GoLeanTimeHistogramBoundaries()
	results := make([]string, 0, len(values)+2)
	for _, f := range append([]float64{pos, neg}, values...) {
		results = append(results, strconv.FormatUint(math.Float64bits(f), 10))
	}
	if got := strings.Join(results, "|"); got != wantBoundaries {
		t.Fatalf("unexpected boundary vector of length %d\n got %s\nwant %s", len(values), got, wantBoundaries)
	}
	for i := 0; ; i++ {
		var row struct {
			D      int64
			Before uint64
			Want   string
		}
		if err := input.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no record fixtures")
			}
			t.Logf("pinned runtime matched %d boundary values and %d counter observations", len(values), i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		bucket, after, changed := runtime.GoLeanTimeHistogramRecord(row.D, row.Before)
		if got := fmt.Sprintf("%d|%d", bucket, after); got != row.Want || changed != 1 {
			t.Fatalf("row %d (%+v): Go %q, changed %d counters", i, row, got, changed)
		}
	}
}
