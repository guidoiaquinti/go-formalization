package sha1

import (
	"bytes"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanSHA1DigestWrite(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SHA1_DIGEST_WRITE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input, Blocks          []byte
		Scratch, WantScratch   [64]byte
		Buffered, WantBuffered int
		Length, WantLength     uint64
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1152 {
		t.Fatalf("got %d cases, want 1152", len(rows))
	}
	for i, row := range rows {
		words := [5]uint32{0x01234567, 0x89abcdef, 0x11223344, 0xaabbccdd, 0x00112233}
		state := digest{h: words, x: row.Scratch, nx: row.Buffered, len: row.Length}
		oracle := digest{h: words}
		if len(row.Blocks) != 0 {
			blockGeneric(&oracle, row.Blocks)
		}
		input := bytes.Clone(row.Input)
		n, err := state.Write(input)
		if err != nil || n != len(input) || !bytes.Equal(input, row.Input) ||
			state.h != oracle.h || state.len != row.WantLength || state.nx != row.WantBuffered ||
			state.x != row.WantScratch {
			t.Fatalf("row %d: count %d, error %v, state %+v", i, n, err, state)
		}
	}
	t.Logf("%d digest.Write cases passed", len(rows))
}
