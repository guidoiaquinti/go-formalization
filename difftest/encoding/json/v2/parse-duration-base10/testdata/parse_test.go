package json

import (
	"encoding/gob"
	"errors"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanParseDurationBase10(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_PARSE_DURATION_BASE10"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input, Status string
		Base          uint64
		Want          int64
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	for i, r := range rows {
		got, err := parseDurationBase10([]byte(r.Input), r.Base)
		status := "ok"
		switch {
		case errors.Is(err, strconv.ErrSyntax):
			status = "syntax"
		case errors.Is(err, strconv.ErrRange):
			status = "range"
		case err != nil:
			t.Fatalf("row %d %+v: unexpected error %v", i, r, err)
		}
		if int64(got) != r.Want || status != r.Status {
			t.Fatalf("row %d %+v: got duration %d and error %v", i, r, got, err)
		}
	}
	t.Logf("%d parseDurationBase10 cases passed", len(rows))
}
