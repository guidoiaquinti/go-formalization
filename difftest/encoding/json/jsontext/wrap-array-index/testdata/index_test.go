package jsontext

import (
	"encoding/gob"
	"errors"
	"os"
	"testing"
)

func TestGoLeanWrapArrayIndex(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_WRAP_ARRAY_INDEX"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Mode         int
		Index        int64
		Suffix, Want string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60036 {
		t.Fatalf("got %d rows", len(rows))
	}
	base := errors.New("original")
	for i, row := range rows {
		var input, underlying error
		var existing *pointerSuffixError
		switch row.Mode {
		case 0:
		case 1:
			input, underlying = base, base
		case 2:
			input = existing // typed nil
			underlying = input
		case 3:
			existing = &pointerSuffixError{error: base, reversePointer: []byte(row.Suffix)}
			input, underlying = existing, base
		}
		got, ok := wrapWithArrayIndex(input, row.Index).(*pointerSuffixError)
		if !ok || got == nil || got.error != underlying ||
			(got == existing) != (row.Mode == 3) || string(got.reversePointer) != row.Want {
			t.Fatalf("row %d %+v: unexpected wrapper %#v", i, row, got)
		}
	}
	t.Logf("%d cases passed", len(rows))
}
