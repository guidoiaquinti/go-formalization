package json

import (
	"encoding/gob"
	"math"
	"os"
	"testing"
	"time"
)

func TestGoLeanTimeAppendMarshal(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_APPEND_MARSHAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Index, Mode      int
		Prefix, Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 44 {
		t.Fatalf("got %d cases, want 44", len(rows))
	}
	calendar := func(year, offset int) time.Time {
		return time.Date(year, 2, 3, 4, 5, 6, 0, time.FixedZone("", offset*60))
	}
	times := []time.Time{time.Unix(-1, 999999999).UTC(),
		calendar(2001, 330), calendar(2001, 24*60), calendar(2001, -24*60),
		calendar(2001, 100*60), calendar(10000, 0)}
	for _, row := range rows {
		codec := timeArshaler{tt: times[row.Index]}
		switch row.Mode {
		case 0:
		case 1:
			codec.format = time.RFC3339
		case 2:
			codec.base, codec.format = math.MaxUint, "2006"
		default:
			codec.base = []uint64{1, 1000, 1000000, 1000000000}[row.Mode-3]
		}
		state, err := codec.appendMarshal([]byte(row.Prefix))
		status := "ok"
		if err != nil {
			switch err.Error() {
			case "year outside of range [0,9999]":
				status = "year"
			case "timezone hour outside of range [0,23]":
				status = "zone"
			default:
				t.Fatalf("row %+v: unexpected error: %v", row, err)
			}
		}
		if got := string(state) + "|" + status; got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d timeArshaler.appendMarshal cases passed", len(rows))
}
