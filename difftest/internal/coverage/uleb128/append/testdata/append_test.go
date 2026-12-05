package uleb128

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanUleb128Append(t *testing.T) {
	var rows strings.Builder
	observe := func(value uint, prefix []byte) {
		old := bytes.Clone(prefix)
		want := binary.AppendUvarint(bytes.Clone(prefix), uint64(value))
		got := AppendUleb128(prefix, value)
		if !bytes.Equal(got, want) || !bytes.Equal(prefix, old) {
			t.Fatalf("AppendUleb128(%x,%d)=%x want %x", old, value, got, want)
		}
		if decoded, count := binary.Uvarint(got[len(old):]); decoded != uint64(value) || count != len(got)-len(old) {
			t.Fatalf("encoded %d decoded as %d, count %d", value, decoded, count)
		}
		fmt.Fprint(&rows, value)
		for _, b := range old {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('|')
		for i, b := range got {
			if i != 0 {
				rows.WriteByte(' ')
			}
			fmt.Fprint(&rows, b)
		}
		rows.WriteByte('\n')
	}
	for value := range 256 {
		observe(uint(value), nil)
	}
	for shift := 7; shift <= 63; shift += 7 {
		for _, delta := range []uint64{^uint64(0), 0, 1} {
			value := uint64(1) << shift
			observe(uint(value+delta), []byte{0xff, 0})
		}
	}
	observe(^uint(0), []byte{})
	observe(^uint(0)-1, make([]byte, 0, 16))
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			prefix := make([]byte, j%9, j%9+16*(j%2))
			for i := range prefix {
				prefix[i] = byte(random.Uint32())
			}
			observe(uint(random.Uint64()), prefix)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ULEB128_APPEND_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
