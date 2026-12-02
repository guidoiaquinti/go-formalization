package json

import (
	"encoding/gob"
	"errors"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestGoLeanParseTimeUnix(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_PARSE_TIME_UNIX"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input, Expected string
		Scale           uint64
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60148 {
		t.Fatalf("got %d cases, want 60148", len(rows))
	}
	for i, row := range rows {
		parsed, err := parseTimeUnix([]byte(row.Input), row.Scale)
		var got string
		switch {
		case err == nil:
			if parsed.Location() != time.UTC {
				t.Fatalf("row %d: non-UTC result", i)
			}
			got = fmt.Sprintf("%d:%d", parsed.Unix(), parsed.Nanosecond())
		case errors.Is(err, strconv.ErrSyntax):
			got = "syntax"
		case errors.Is(err, strconv.ErrRange):
			got = "range"
		default:
			t.Fatalf("row %d: unexpected error %v", i, err)
		}
		if got != row.Expected {
			t.Fatalf("row %d %+v: got %q", i, row, got)
		}
	}
	t.Logf("%d parseTimeUnix cases passed", len(rows))
}
