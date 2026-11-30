package time_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func fixedBytes(s string) string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}

func fixedWire(s time.GoLeanFixedZoneState) string {
	rows := make([]string, len(s.Lookups))
	for i, q := range s.Lookups {
		rows[i] = fmt.Sprintf("%s,%d,%d,%d,%t", fixedBytes(q.Name), q.Offset, q.Start, q.Stop, q.Daylight)
	}
	return fmt.Sprintf("%s:%s,%d,%t:%d,%d,%t,%t:%d,%d:%s:%s", fixedBytes(s.Name), fixedBytes(s.ZoneName),
		s.Offset, s.Daylight, s.When, s.Index, s.Std, s.UTC, s.Start, s.Stop, fixedBytes(s.Extension), strings.Join(rows, ";"))
}

func TestGoLeanFixedZone(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_FIXED_ZONE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Name   []byte
			Offset int
			Want   string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		a, b, shared := time.GoLeanFixedZone(string(c.Name), c.Offset)
		got := fmt.Sprintf("%t|%s|%s", shared, fixedWire(a), fixedWire(b))
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
