package jsontext

import (
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanReformatArray(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REFORMAT_ARRAY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Mode, Depth, Size, Issue, Index int
		Input, Output                   string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60040 {
		t.Fatalf("got %d cases", len(rows))
	}
	for i, r := range rows {
		var e encoderState
		e.reset(nil, nil, Multiline(r.Mode%2 == 1), SpaceAfterComma(r.Mode >= 2))
		if r.Issue == 4 {
			func() {
				defer func() {
					if got := recover(); got != "BUG: reformatArray must be called with a buffer that starts with '['" {
						t.Fatalf("row %d: unexpected panic %v", i, got)
					}
				}()
				e.reformatArray([]byte("#"), Value(r.Input), r.Depth)
			}()
			continue
		}
		got, size, err := e.reformatArray([]byte("#"), Value(r.Input), r.Depth)
		index := -1
		if wrapped, ok := err.(*pointerSuffixError); ok {
			if len(wrapped.reversePointer) < 2 || wrapped.reversePointer[0] != '/' {
				t.Fatalf("row %d: invalid index suffix %q", i, wrapped.reversePointer)
			}
			index, err = strconv.Atoi(string(wrapped.reversePointer[1:]))
			if err != nil {
				t.Fatal(err)
			}
			err = wrapped.error
		}
		issue := 0
		switch err {
		case io.ErrUnexpectedEOF:
			issue = 1
		case errMaxDepth:
			issue = 3
		case nil:
		default:
			issue = 2
		}
		if string(got) != r.Output || size != r.Size || issue != r.Issue || index != r.Index {
			t.Fatalf("row %d %+v: got %q, %d, %v at index %d", i, r, got, size, err, index)
		}
	}
}
