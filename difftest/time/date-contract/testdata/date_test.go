package time_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

func TestGoLeanDateContract(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_DATE_CONTRACT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Wall, Ext        uint64
			Mode, West, East int
			Fields           [7]int
			Delta            [3]int
			Want             string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		result, panicked, y, w := time.GoLeanCivilOperations(row.Wall, row.Ext, row.Mode, row.West, row.East, row.Fields, row.Delta)
		date := fmt.Sprintf("%d,%d,%d", result[0], result[1], result[2])
		if panicked {
			date = "panic"
		}
		got := fmt.Sprintf("%s|%d,%d,%d|%d,%d", date, result[3], result[4], result[5], y, w)
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}
