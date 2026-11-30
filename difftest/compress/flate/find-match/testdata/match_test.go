package flate

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanFindMatch(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FIND_MATCH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		A, B, Width, Chain, Nice, Cost, Linked int
		Length, Offset                         int
		Found                                  bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60144 {
		t.Fatalf("got %d rows", len(rows))
	}
	d := compressor{state: new(advancedState), h: newHuffmanEncoder(256), window: make([]byte, 96)}
	d.state.hashOffset = 100
	for i := 72; i < len(d.window); i++ {
		d.window[i] = 42
	}
	for i, r := range rows {
		clear(d.window[:72])
		for p := 32; p < 32+r.A; p++ {
			d.window[p] = 42
		}
		for p := 4; p < 4+r.B; p++ {
			d.window[p] = 42
		}
		d.chain, d.nice = int32(r.Chain), int32(r.Nice)
		d.h.codes[42].set(0, uint8(r.Cost))
		d.state.hashPrev[32] = 104 * int32(r.Linked)
		d.state.hashPrev[4] = 0
		length, offset, found := d.findMatch(72, 32, int32(r.Width))
		if int(length) != r.Length || int(offset) != r.Offset || found != r.Found {
			t.Fatalf("row %d %+v: got %d %d %t", i, r, length, offset, found)
		}
	}
}
