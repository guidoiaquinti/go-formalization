package time_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func formatBytes(raw []byte) string {
	cells := make([]string, len(raw))
	for i, c := range raw {
		cells[i] = strconv.Itoa(int(c))
	}
	return strings.Join(cells, ",")
}

func formatResult(back []byte, size int, operation func([]byte) []byte) string {
	old := slices.Clone(back)
	out := operation(old[:size:len(old)])
	shared := len(old) == 0 && cap(out) == 0
	if len(old) > 0 && cap(out) > 0 {
		shared = &old[0] == &out[:1][0]
	}
	return fmt.Sprintf("%s:%s:%t", formatBytes(out), formatBytes(old), shared)
}

func TestGoLeanFormatAppend(t *testing.T) {
	if code := time.GoLeanFractionTrimCode(); code != 35 {
		t.Fatalf("pinned trim code is %d", code)
	}
	f, err := os.Open(os.Getenv("GOLEAN_TIME_FORMAT_APPEND"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Back                                []byte
			Length, Value, Width, Nanos, Format int
			Want                                string
		}
		if err := d.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		intResult := formatResult(row.Back, row.Length, func(b []byte) []byte {
			return time.GoLeanAppendInteger(b, row.Value, row.Width)
		})
		nanoResult := formatResult(row.Back, row.Length, func(b []byte) []byte {
			return time.GoLeanAppendNanoseconds(b, row.Nanos, row.Format)
		})
		if got := intResult + "|" + nanoResult; got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}
