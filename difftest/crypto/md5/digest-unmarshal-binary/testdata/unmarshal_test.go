package md5

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanMD5DigestUnmarshalBinary(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_MD5_DIGEST_UNMARSHAL_BINARY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input    []byte
		Words    [4]uint32
		Scratch  [64]byte
		Buffered int
		Length   uint64
		Status   string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 514 {
		t.Fatalf("got %d cases, want 514", len(rows))
	}
	initial := digest{s: [4]uint32{1, 2, 3, 4}, nx: 7, len: 7}
	for i := range initial.x {
		initial.x[i] = 85
	}
	for i, row := range rows {
		state := initial
		err := state.UnmarshalBinary(row.Input)
		status := "ok"
		if err != nil {
			switch err.Error() {
			case "crypto/md5: invalid hash state identifier":
				status = "identifier"
			case "crypto/md5: invalid hash state size":
				status = "size"
			default:
				t.Fatalf("row %d: unexpected error: %v", i, err)
			}
		}
		want := digest{s: row.Words, x: row.Scratch, nx: row.Buffered, len: row.Length}
		if status != row.Status || state != want {
			t.Fatalf("row %d: got status %q and state %+v, want %q and %+v", i, status, state, row.Status, want)
		}
	}
	t.Logf("%d digest.UnmarshalBinary cases passed", len(rows))
}
