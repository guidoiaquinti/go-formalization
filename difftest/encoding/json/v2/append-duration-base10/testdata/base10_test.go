package json

import (
	"encoding/gob"
	"os"
	"testing"
	"time"
)

func TestGoLeanDurationBase10(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DURATION_BASE10"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Duration int64
		Scale    uint64
		Prefix   string
		Want     string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60_780 {
		t.Fatalf("got %d cases, expected 60780", len(rows))
	}
	for i, r := range rows {
		got := appendDurationBase10([]byte(r.Prefix), time.Duration(r.Duration), r.Scale)
		if string(got) != r.Want {
			t.Fatalf("row %d duration %d scale %d prefix %q: Go %q, expected %q", i, r.Duration, r.Scale, r.Prefix, got, r.Want)
		}
	}
	t.Logf("all %d cases passed", len(rows))
}
