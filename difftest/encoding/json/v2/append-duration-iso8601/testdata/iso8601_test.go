package json

import (
	"encoding/gob"
	"os"
	"testing"
	"time"
)

func TestGoLeanDurationISO8601(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DURATION_ISO8601"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Duration int64
		Prefix   string
		Want     string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60_078 {
		t.Fatalf("got %d cases, expected 60078", len(rows))
	}
	for i, r := range rows {
		got := appendDurationISO8601([]byte(r.Prefix), time.Duration(r.Duration))
		if string(got) != r.Want {
			t.Fatalf("row %d duration %d prefix %q: Go %q, expected %q", i, r.Duration, r.Prefix, got, r.Want)
		}
	}
	t.Logf("all %d cases passed", len(rows))
}
