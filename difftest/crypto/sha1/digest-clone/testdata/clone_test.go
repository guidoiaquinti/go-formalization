package sha1

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanSHA1DigestClone(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SHA1_DIGEST_CLONE"))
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
	for _, row := range rows {
		want := digest{h: row.Words, x: row.Scratch, nx: row.Buffered, len: row.Length}
		original := want
		result, err := original.Clone()
		copy, ok := result.(*digest)
		if err != nil || !ok || copy == nil || copy == &original || *copy != want || original != want {
			t.Fatalf("length %d, buffered %d: unexpected clone %v, error %v", row.Length, row.Buffered, result, err)
		}
		copy.Reset()
		copy.x[0] ^= 0xff
		if original != want {
			t.Fatalf("length %d, buffered %d: changing the clone changed the original", row.Length, row.Buffered)
		}
	}
	t.Logf("%d digest.Clone cases passed", len(rows))
}
