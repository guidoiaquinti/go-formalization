package jsontext

import (
	"encoding/gob"
	"io"
	"os"
	"testing"
)

func unwriteMemberPanic(e *encoderState) (p any) {
	defer func() { p = recover() }()
	e.UnwriteEmptyObjectMember(nil)
	return nil
}

func TestGoLeanUnwriteEmptyMember(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNWRITE_MEMBER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Quoted, Value, Before, After              string
		Multi, Duplicate, Prior, Restore, Removed bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60160 {
		t.Fatalf("got %d fixtures", len(rows))
	}
	for i, r := range rows {
		e := NewEncoder(io.Discard, WithIndent("  "), Multiline(r.Multi), AllowDuplicateNames(r.Duplicate), PreserveRawStrings(true))
		e.s.wr = nil
		if err := e.WriteToken(BeginObject); err != nil {
			t.Fatal(err)
		}
		if r.Prior {
			if err := e.WriteToken(String("prior")); err != nil {
				t.Fatal(err)
			}
			if err := e.WriteValue(Value("1")); err != nil {
				t.Fatal(err)
			}
		}
		if err := e.WriteValue(Value(r.Quoted)); err != nil {
			t.Fatal(err)
		}
		if err := e.WriteValue(Value(r.Value)); err != nil {
			t.Fatal(err)
		}
		if string(e.s.Buf) != r.Before {
			t.Fatalf("row %d setup: got %q, expected %q", i, e.s.Buf, r.Before)
		}
		beforeLen := e.s.Tokens.Last.Length()
		var previous *string
		if r.Restore {
			s := "prior"
			previous = &s
		}
		removed := e.s.UnwriteEmptyObjectMember(previous)
		wantLen := beforeLen
		if r.Removed {
			wantLen -= 2
		}
		if removed != r.Removed || string(e.s.Buf) != r.After || e.s.Tokens.Last.Length() != wantLen {
			t.Fatalf("row %d value %q: got removed=%t buffer=%q length=%d, expected %t %q %d", i, r.Value, removed, e.s.Buf, e.s.Tokens.Last.Length(), r.Removed, r.After, wantLen)
		}
		if removed {
			if r.Restore {
				if got := string(e.s.Names.getUnquoted(0)); got != "prior" {
					t.Fatalf("row %d restored name %q", i, got)
				}
			} else if e.s.Names.offsets[0] != invalidOffset {
				t.Fatalf("row %d name slot was not cleared", i)
			}
			if err := e.WriteValue(Value(r.Quoted)); err != nil {
				t.Fatalf("row %d could not reinsert: %v", i, err)
			}
		}
	}
	for _, last := range []stateEntry{0, 1, 1 << 63, 1<<63 | 1} {
		var e encoderState
		e.Tokens.Last = last
		e.Buf = []byte("{")
		if got := unwriteMemberPanic(&e); got != "BUG: must be called on an object after writing a value" || string(e.Buf) != "{" || e.Tokens.Last != last {
			t.Fatalf("invalid state %x: panic %v", last, got)
		}
	}
	t.Logf("%d member cases and four invalid states passed", len(rows))
}
