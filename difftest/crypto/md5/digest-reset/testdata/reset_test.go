package md5

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanMD5DigestReset(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MD5_DIGEST_RESET"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Words    [4]uint32
		Scratch  [64]byte
		Buffered int
		Length   uint64
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 128 {
		t.Fatalf("got %d cases, want 128", len(rows))
	}
	constants := [4]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476}
	for _, row := range rows {
		state := digest{s: row.Words, x: row.Scratch, nx: row.Buffered, len: row.Length}
		state.Reset()
		if state.s != constants || state.nx != 0 || state.len != 0 || state.x != row.Scratch {
			t.Fatalf("length %d, buffered %d: unexpected state after reset: %+v", row.Length, row.Buffered, state)
		}
	}
	t.Logf("%d digest.Reset cases passed", len(rows))
}
