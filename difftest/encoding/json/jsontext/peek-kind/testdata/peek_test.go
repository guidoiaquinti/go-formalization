package jsontext

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"testing"
)

type peekFixture struct {
	Mode                    int
	Prefix, Suffix          string
	Cached, Position, Issue int
	Kind                    byte
}

func TestGoLeanPeekKind(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_PEEK_KIND"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []peekFixture
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 10794 {
		t.Fatalf("got %d fixtures", len(rows))
	}
	t.Run("helper", func(t *testing.T) {
		checkPeekKind(t, rows, func(d *Decoder) Kind { return d.s.PeekKind() })
	})
	t.Run("public", func(t *testing.T) {
		checkPeekKind(t, rows, (*Decoder).PeekKind)
	})
}

func checkPeekKind(t *testing.T, rows []peekFixture, peek func(*Decoder) Kind) {
	t.Helper()
	tokenCounts := []int{0, 1, 2, 1, 2, 3}
	for i, r := range rows {
		d := getBufferedDecoder([]byte(r.Prefix))
		for range tokenCounts[r.Mode] {
			if _, err := d.ReadToken(); err != nil {
				t.Fatalf("row %d: setup failed: %v", i, err)
			}
		}
		if d.s.prevEnd != len(r.Prefix) {
			t.Fatalf("row %d: incorrect cursor %d", i, d.s.prevEnd)
		}
		d.s.buf = []byte(r.Prefix + r.Suffix)
		d.s.peekPos = r.Cached
		if r.Cached < 0 {
			d.s.peekErr = io.ErrClosedPipe
		}
		got := peek(d)
		cached := d.s.peekErr
		issue := 0
		switch {
		case cached == io.EOF:
			issue = 1
		case errors.Is(cached, io.ErrUnexpectedEOF):
			issue = 2
		case cached != nil:
			var syntactic *SyntacticError
			if !errors.As(cached, &syntactic) {
				t.Fatalf("row %d: unexpected error type %T", i, cached)
			}
			issue = 3
		}
		if byte(got) != r.Kind || d.s.peekPos != r.Position || issue != r.Issue ||
			d.s.prevEnd != len(r.Prefix) || string(d.s.buf) != r.Prefix+r.Suffix {
			t.Fatalf("row %d %+v: kind=%d position=%d issue=%d error=%v", i, r, got, d.s.peekPos, issue, cached)
		}
		putBufferedDecoder(d)
	}
	t.Logf("%d cases passed", len(rows))
}
