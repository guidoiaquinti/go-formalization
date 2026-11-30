package time_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

func TestGoLeanZoneFields(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_ZONE_FIELDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Wall, Ext, Absolute uint64
			Mode, West, East    int
			Full                bool
			Want                string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		name, offset, dst, b, abs, v := time.GoLeanZoneFields(row.Wall, row.Ext, row.Mode, row.West, row.East, row.Absolute, row.Full)
		got := fmt.Sprintf("%s,%d|%t|%d,%d,%d:%d,%d,%d|%d|%d,%d,%d|%d,%d,%d,%d", name, offset, dst,
			b[0], b[1], b[2], b[3], b[4], b[5], abs, v[0], v[1], v[2], v[3], v[4], v[5], v[6])
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}
