package jsontext

import (
	"encoding/gob"
	"io"
	"os"
	"testing"
)

func unwriteNamePanic(e *encoderState) (p any) {
	defer func() { p = recover() }()
	e.UnwriteOnlyObjectMemberName()
	return nil
}

func TestGoLeanUnwriteOnlyName(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNWRITE_NAME"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Quoted, Name     string
		Multi, Duplicate bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60030 {
		t.Fatalf("got %d fixtures", len(rows))
	}
	for i, r := range rows {
		e := NewEncoder(io.Discard, WithIndent("  "), Multiline(r.Multi), AllowDuplicateNames(r.Duplicate), PreserveRawStrings(true))
		if err := e.WriteToken(BeginObject); err != nil {
			t.Fatal(err)
		}
		if err := e.WriteValue(Value(r.Quoted)); err != nil {
			t.Fatalf("row %d setup: %v", i, err)
		}
		before := "{"
		if r.Multi {
			before += "\n  "
		}
		if got := string(e.s.Buf); got != before+r.Quoted {
			t.Fatalf("row %d: unexpected encoded input %q, expected %q", i, got, before+r.Quoted)
		}
		if got := e.s.UnwriteOnlyObjectMemberName(); got != r.Name || string(e.s.Buf) != "{" || e.s.Tokens.Last.Length() != 0 ||
			e.s.Names.offsets[len(e.s.Names.offsets)-1] != invalidOffset {
			t.Fatalf("row %d: name %q, expected %q; remaining %q; state %x", i, got, r.Name, e.s.Buf, e.s.Tokens.Last)
		}
		if err := e.WriteValue(Value(r.Quoted)); err != nil {
			t.Fatalf("row %d: could not reinsert name: %v", i, err)
		}
	}
	for _, last := range []stateEntry{0, 1, 1 << 63, 1<<63 | 2} {
		var e encoderState
		e.Tokens.Last = last
		e.Buf = []byte("{")
		if got := unwriteNamePanic(&e); got != "BUG: must be called on an object after writing first name" || string(e.Buf) != "{" || e.Tokens.Last != last {
			t.Fatalf("invalid state %x: panic %v, buffer %q", last, got, e.Buf)
		}
	}
	t.Logf("%d name rolls back and four invalid-state cases passed", len(rows))
}
