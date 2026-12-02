package json

import (
	"encoding/gob"
	"errors"
	"fmt"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanParseDurationISO8601(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_PARSE_DURATION_ISO8601"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input, Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60025 {
		t.Fatalf("got %d cases, want 60025", len(rows))
	}
	for i, row := range rows {
		parsed, err := parseDurationISO8601([]byte(row.Input))
		var status string
		switch {
		case err == nil:
			status = "ok"
		case errors.Is(err, strconv.ErrSyntax):
			status = "syntax"
		case errors.Is(err, strconv.ErrRange):
			status = "range"
		case errors.Is(err, errInaccurateDateUnits):
			status = "inaccurate"
		default:
			t.Fatalf("row %d: unexpected error %v", i, err)
		}
		got := fmt.Sprintf("%d:%s", parsed, status)
		if got != row.Expected {
			t.Fatalf("row %d %+v: got %q", i, row, got)
		}
	}
	t.Logf("%d parseDurationISO8601 cases passed", len(rows))
}
