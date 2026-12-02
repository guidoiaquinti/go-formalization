package sha1

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanSHA1DigestReset(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SHA1_DIGEST_RESET"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Words    [5]uint32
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
	constants := [5]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0}
	for _, row := range rows {
		state := digest{h: row.Words, x: row.Scratch, nx: row.Buffered, len: row.Length}
		state.Reset()
		if state.h != constants || state.nx != 0 || state.len != 0 || state.x != row.Scratch {
			t.Fatalf("length %d, buffered %d: unexpected state after reset: %+v", row.Length, row.Buffered, state)
		}
	}
	t.Logf("%d digest.Reset cases passed", len(rows))
}
