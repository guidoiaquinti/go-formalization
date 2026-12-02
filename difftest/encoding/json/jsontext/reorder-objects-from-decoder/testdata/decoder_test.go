package jsontext

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"fmt"
	"os"
	"testing"
)

func TestGoLeanReorderObjectsFromDecoder(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REORDER_OBJECTS_FROM_DECODER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input, Expected string
		Length          int
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 24 {
		t.Fatalf("got %d cases, want 24", len(rows))
	}
	for i, row := range rows {
		b := []byte("null " + row.Input + " false")
		d := getBufferedDecoder(b)
		d.s.Flags.Set(jsonflags.AllowDuplicateNames | jsonflags.AllowInvalidUTF8 | 1)
		if prior, err := d.ReadValue(); err != nil || string(prior) != "null" {
			t.Fatalf("row %d: setup %q, %v", i, prior, err)
		}
		scratch := make([]byte, row.Length)
		mustReorderObjectsFromDecoder(d, &scratch)
		end := d.InputOffset()
		if got := fmt.Sprintf("%d|%d|%s", end, len(scratch), b[5:end]); got != row.Expected {
			t.Fatalf("row %d %+v: got %q", i, row, got)
		}
		if following, err := d.ReadValue(); err != nil || string(following) != "false" {
			t.Fatalf("row %d: next value %q, %v", i, following, err)
		}
		putBufferedDecoder(d)
	}
	t.Logf("%d mustReorderObjectsFromDecoder cases passed", len(rows))
}
