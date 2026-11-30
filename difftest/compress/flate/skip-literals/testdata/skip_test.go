package flate

import (
	"encoding/gob"
	"io"
	"os"
	"testing"
)

func TestGoLeanSkipLiterals(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SKIP_LITERALS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Counter, Chain, Index, End, MaxInsert, Count int
		Available, Fail                              bool
		Final, Tokens, Emitted, Inserted, Block      int
		FinalAvailable, OK                           bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60034 {
		t.Fatalf("got %d rows", len(rows))
	}
	var d compressor
	d.state = new(advancedState)
	d.window = make([]byte, 64)
	for i := range d.window {
		d.window[i] = byte(31*i + 17)
	}
	for i, r := range rows {
		s := d.state
		s.literalCounter, s.index, s.maxInsertIndex = uint16(r.Counter), int32(r.Index), int32(r.MaxInsert)
		s.hashOffset, s.chainHead = 100, -1
		d.chain, d.windowEnd = int32(r.Chain), int32(r.End)
		d.blockStart, d.err, d.byteAvailable = 0, nil, r.Available
		d.tokens.Reset()
		if r.Count != 0 {
			d.w = newHuffmanBitWriter(io.Discard)
			if r.Fail {
				d.w.err = io.ErrClosedPipe
			}
			for range r.Count {
				d.tokens.AddLiteral(0)
			}
		}
		for p := r.Index; p < r.MaxInsert; p++ {
			s.hashHead[hash4(d.window[p:])] = 7
			s.hashPrev[p] = -1
		}
		got := d.skipLiterals()
		if got != r.OK || int(s.index) != r.Final || d.byteAvailable != r.FinalAvailable ||
			int(d.tokens.n) != r.Tokens || (r.Block >= 0 && int(d.blockStart) != r.Block) ||
			(r.Block < 0 && d.blockStart != 0) || (d.err != nil) != !r.OK {
			t.Fatalf("row %d %+v: got ok=%t index=%d available=%t tokens=%d block=%d err=%v", i, r, got, s.index, d.byteAvailable, d.tokens.n, d.blockStart, d.err)
		}
		start := r.Index - 1
		first := r.Count
		if r.Block >= 0 && r.OK {
			start += 32768 - r.Count
			first = 0
		}
		for j := first; j < r.Tokens; j++ {
			if got := d.tokens.tokens[j]; got != token(d.window[start+j-first]) {
				t.Fatalf("row %d: wrong literal at %d", i, j)
			}
		}
		for p := r.Index; p < r.MaxInsert; p++ {
			head, prev := int32(7), int32(-1)
			if p < r.Index+r.Inserted {
				head, prev = int32(p)+100, 7
			}
			if s.hashHead[hash4(d.window[p:])] != head || s.hashPrev[p] != prev {
				t.Fatalf("row %d: wrong hash update at %d", i, p)
			}
		}
		if (r.Inserted > 0 && s.chainHead != 7) || (r.Inserted == 0 && s.chainHead != -1) {
			t.Fatalf("row %d: incorrect chain head %d", i, s.chainHead)
		}
	}
}
