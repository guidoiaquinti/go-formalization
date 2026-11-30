package time_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

func TestGoLeanLocalFields(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_LOCAL_FIELDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Wall, Ext        uint64
			Mode, West, East int
			Want             string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		abs, zoneAbs, zone, offset, v := time.GoLeanLocalFields(row.Wall, row.Ext, row.Mode, row.West, row.East)
		got := fmt.Sprintf("%d|%s,%d,%d|%d,%d,%d|%d|%d|%d|%d|%d|%d,%d,%d|%d|%d|%d",
			abs, zone, offset, zoneAbs, v[0], v[1], v[2], v[3], v[4], v[5], v[6], v[7],
			v[8], v[9], v[10], v[11], v[12], v[13])
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}
