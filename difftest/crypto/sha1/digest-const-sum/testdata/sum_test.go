package sha1

import (
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanSHA1ConstSum(t *testing.T) {
	path := os.Getenv("GOLEAN_SHA1_CONST_SUM")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Words   [5]uint32
		Length  uint64
		Scratch [64]byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51000 {
		t.Fatalf("got %d profiles, want 51000", len(rows))
	}
	expected := make([]string, len(rows))
	for i, row := range rows {
		n := int(row.Length % chunk)
		state := digest{h: row.Words, len: row.Length, nx: n, x: row.Scratch}
		ordinary := state
		wantDigest := ordinary.checkSum()
		var blocks [2 * chunk]byte
		copy(blocks[:n], row.Scratch[:n])
		blocks[n] = 0x80
		if n < 56 {
			binary.BigEndian.PutUint64(blocks[56:], row.Length<<3)
		}
		binary.BigEndian.PutUint64(blocks[120:], row.Length<<3)
		oracle := state
		blockGeneric(&oracle, blocks[:])
		got := state.constSum()
		if got != wantDigest || state.h != oracle.h || state.nx != n ||
			state.len != row.Length || state.x != ([chunk]byte)(blocks[chunk:]) {
			t.Fatalf("row %d length %d: digest %x, want %x, state %+v", i, row.Length, got, wantDigest, state)
		}
		var wire strings.Builder
		fmt.Fprintf(&wire, "%d %d %d %d %d", oracle.h[0], oracle.h[1], oracle.h[2], oracle.h[3], oracle.h[4])
		for _, data := range [][]byte{wantDigest[:], blocks[chunk:]} {
			for _, b := range data {
				fmt.Fprintf(&wire, " %d", b)
			}
		}
		expected[i] = wire.String()
	}
	out, err := os.Create(path + "-out")
	if err != nil {
		t.Fatal(err)
	}
	if err := gob.NewEncoder(out).Encode(expected); err != nil {
		out.Close()
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d constSum profiles passed", len(rows))
}
