package sha1

import (
	"bytes"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanSHA1DigestMarshalBinary(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SHA1_DIGEST_MARSHAL_BINARY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Words    [5]uint32
		Scratch  [64]byte
		Buffered int
		Length   uint64
		Expected []byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 128 {
		t.Fatalf("got %d cases, want 128", len(rows))
	}
	for i, row := range rows {
		state := digest{h: row.Words, x: row.Scratch, nx: row.Buffered, len: row.Length}
		before := state
		first, err := state.MarshalBinary()
		second, secondErr := state.MarshalBinary()
		if err != nil || secondErr != nil || !bytes.Equal(first, row.Expected) ||
			!bytes.Equal(second, row.Expected) || state != before {
			t.Fatalf("row %d: unexpected snapshots or errors %v, %v", i, err, secondErr)
		}
		first[0] ^= 0xff
		if !bytes.Equal(second, row.Expected) || state != before {
			t.Fatalf("row %d: modifying one snapshot changed another snapshot or the digest", i)
		}
	}
	t.Logf("%d digest.MarshalBinary calls passed", len(rows)*2)
}
