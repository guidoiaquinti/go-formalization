package jsontext

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"testing"
)

func TestGoLeanReformatValue(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REFORMAT_VALUE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Mode, Size, Issue int
		Input, Output     string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60048 {
		t.Fatalf("got %d cases", len(rows))
	}
	options := [][]Options{nil, {PreserveRawStrings(true)},
		{CanonicalizeRawInts(true), CanonicalizeRawFloats(true)}, {EscapeForHTML(true)}}
	for i, r := range rows {
		var e encoderState
		e.reset(nil, nil, options[r.Mode]...)
		got, size, err := e.reformatValue([]byte("#"), Value(r.Input), 3)
		issue := 0
		if errors.Is(err, io.ErrUnexpectedEOF) {
			issue = 1
		} else if err != nil {
			issue = 2
		}
		if string(got) != r.Output || size != r.Size || issue != r.Issue {
			t.Fatalf("row %d %+v: got %q, %d, %v", i, r, got, size, err)
		}
	}
}
