package runtime_test

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanHistogramExport(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HISTOGRAM_EXPORT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var row struct {
			Mode, Kind, HasPointer, Prior, Buckets, Selected int
			Count, Scalar                                    uint64
			Want                                             string
		}
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no histogram fixtures")
			}
			t.Logf("pinned histogram export and initialization matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		r := runtime.GoLeanHistogramExport(row.Mode, row.Kind != 0, row.HasPointer != 0, row.Prior, row.Buckets, row.Selected, row.Count, row.Scalar)
		values := "nil"
		if r.Counts != nil {
			fields := make([]string, len(r.Counts))
			for j, c := range r.Counts {
				fields[j] = strconv.FormatUint(c, 10)
			}
			values = "[" + strings.Join(fields, ",") + "]"
		}
		got := fmt.Sprintf("%t|%t|%t|%d|%d|%s", r.Panicked, r.HistReused, r.CountsReused, r.Scalar, r.BucketLength, values)
		if got != row.Want {
			t.Fatalf("row %d (%+v): Go %q, want %q", i, row, got, row.Want)
		}
	}
}
