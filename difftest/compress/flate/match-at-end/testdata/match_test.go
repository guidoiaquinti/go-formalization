package flate

import (
	"encoding/gob"
	"io"
	"os"
	"testing"
)

func TestGoLeanMatchAtEnd(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MATCH_AT_END"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		OldLen, OldOffset, Look, MaxInsert, Candidate, Count     int
		Fail                                                     bool
		Window                                                   []byte
		Length, Offset, Index, Tokens, Literals, Inserted, Block int
		Failed                                                   bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60015 {
		t.Fatalf("got %d rows", len(rows))
	}
	var d compressor
	d.state = new(advancedState)
	for i, r := range rows {
		s := d.state
		s.index, s.maxInsertIndex, s.hashOffset, s.chainHead = 49, int32(r.MaxInsert), 100, -1
		d.window, d.blockStart, d.err = r.Window, 0, nil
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
		s.hashHead[hash4(d.window[50:])] = 7
		s.hashHead[hash4(d.window[51:])] = 7
		s.hashPrev[50], s.hashPrev[51] = -1, -1
		if 48+r.OldLen+4 <= len(d.window) {
			s.hashHead[hash4(d.window[48+r.OldLen:])] = int32(r.Candidate + 100 + r.OldLen)
		}
		hashes := [2]uint32{hash4(d.window[50:]), hash4(d.window[51:])}
		heads := [2]int32{s.hashHead[hashes[0]], s.hashHead[hashes[1]]}
		length, offset := d.tryBetterMatchAtEnd(int32(r.OldLen), int32(r.OldOffset), int32(r.Look))
		if int(length) != r.Length || int(offset) != r.Offset || int(s.index) != r.Index ||
			int(d.tokens.n) != r.Tokens || (r.Block >= 0 && int(d.blockStart) != r.Block) ||
			(r.Block < 0 && d.blockStart != 0) || (d.err != nil) != r.Failed {
			t.Fatalf("row %d %+v: length %d offset %d index %d tokens %d block %d err %v",
				i, r, length, offset, s.index, d.tokens.n, d.blockStart, d.err)
		}
		start, at := 48, r.Count
		if r.Block >= 0 && !r.Failed {
			start += 32768 - r.Count
			at = 0
		}
		for j := at; j < r.Tokens; j++ {
			if d.tokens.tokens[j] != token(d.window[start+j-at]) {
				t.Fatalf("row %d: wrong literal at %d", i, j)
			}
		}
		for p := range 2 {
			prev := int32(-1)
			if p < r.Inserted {
				prev = heads[p]
			}
			if s.hashPrev[50+p] != prev {
				t.Fatalf("row %d: wrong previous link at %d", i, p)
			}
		}
	}
}
