package sha1

import (
	"bytes"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanSHA1DigestAppendBinary(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SHA1_DIGEST_APPEND_BINARY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Words            [5]uint32
		Scratch          [64]byte
		Buffered         int
		Length           uint64
		Prefix, Expected []byte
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
		for _, spare := range []int{0, 100} {
			prefix := make([]byte, len(row.Prefix), len(row.Prefix)+spare)
			copy(prefix, row.Prefix)
			got, err := state.AppendBinary(prefix)
			if err != nil || !bytes.Equal(got, row.Expected) || state != before {
				t.Fatalf("row %d, spare %d: got %x, error %v, state changed %t", i, spare, got, err, state != before)
			}
		}
	}
	t.Logf("%d digest.AppendBinary cases passed", len(rows)*2)
}
