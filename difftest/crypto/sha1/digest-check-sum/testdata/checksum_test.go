package sha1

import (
	"encoding/binary"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanSHA1DigestCheckSum(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SHA1_DIGEST_CHECK_SUM"))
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
	if len(rows) != 128 {
		t.Fatalf("got %d cases, want 128", len(rows))
	}
	for i, row := range rows {
		words := [5]uint32{0x01234567, 0x89abcdef, 0x11223344, 0xaabbccdd, 0x98765432}
		state := digest{h: words, x: row.Scratch, nx: row.Buffered, len: row.Length}
		oracle := digest{h: words}
		if len(row.Blocks) != 0 {
			blockGeneric(&oracle, row.Blocks)
		}
		var want [Size]byte
		for i, word := range oracle.h {
			binary.BigEndian.PutUint32(want[4*i:], word)
		}
		got := state.checkSum()
		if got != want || state.h != oracle.h || state.len != row.WantLength ||
			state.nx != 0 || state.x != row.WantScratch {
			t.Fatalf("row %d: checksum %x, want %x, state %+v", i, got, want, state)
		}
	}
	t.Logf("%d digest.checkSum cases passed", len(rows))
}
