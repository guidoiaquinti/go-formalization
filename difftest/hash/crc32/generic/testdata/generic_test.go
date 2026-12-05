package crc32

import (
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

// Divide a reflected polynomial remainder by x eight times. The mask
// is either all ones or zero, so this oracle has no per-bit branch.
func reduceByte(poly, word uint32) uint32 {
	for range 8 {
		mask := uint32(0) - word%2
		word = word/2 ^ (poly & mask)
	}
	return word
}

func TestGoLeanCRC32Generic(t *testing.T) {
	var rows strings.Builder

	addTable := func(poly uint32, index int) {
		t.Helper()
		first, second := simpleMakeTable(poly), simpleMakeTable(poly)
		public, again := MakeTable(poly), MakeTable(poly)
		if first == second {
			t.Fatal("simpleMakeTable returned shared storage")
		}
		kind := 0
		switch poly {
		case IEEE:
			kind = 1
			if public != IEEETable || again != public {
				t.Fatal("MakeTable did not return the shared IEEE table")
			}
		case Castagnoli:
			kind = 2
			if public != castagnoliTable || again != public {
				t.Fatal("MakeTable did not return the shared Castagnoli table")
			}
		default:
			if public == again {
				t.Fatal("MakeTable shared a custom table")
			}
		}
		for i := range first {
			want := reduceByte(poly, uint32(i))
			if first[i] != want || public[i] != want {
				t.Fatalf("table poly=%#x index=%d: simple=%#x public=%#x want=%#x", poly, i, first[i], public[i], want)
			}
		}
		fmt.Fprintf(&rows, "0 %d %d|%d %d %d\n", poly, index, kind, first[index], public[index])
	}

	addUpdate := func(poly, crc uint32, payload []byte) {
		t.Helper()
		table := simpleMakeTable(poly)
		originalTable := *table
		originalPayload := bytes.Clone(payload)
		got := simpleUpdate(crc, table, payload)
		split := len(payload) / 2
		if staged := simpleUpdate(simpleUpdate(crc, table, payload[:split]), table, payload[split:]); staged != got {
			t.Fatalf("update at split %d: segmented=%#x complete=%#x", split, staged, got)
		}
		raw := ^crc
		for _, b := range payload {
			raw = reduceByte(poly, raw^uint32(b))
		}
		if want := ^raw; got != want || *table != originalTable || !bytes.Equal(payload, originalPayload) {
			t.Fatalf("update poly=%#x crc=%#x data=%x: got %#x want %#x or modified input", poly, crc, payload, got, want)
		}
		fmt.Fprintf(&rows, "1 1 %d %d", poly, crc)
		for _, b := range payload {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|%d\n", got)
	}

	for _, poly := range []uint32{0, 1, 0x80000000, IEEE, Castagnoli, Koopman, math.MaxUint32} {
		for index := range 256 {
			addTable(poly, index)
			addUpdate(poly, math.MaxUint32, []byte{byte(index)})
		}
	}
	addUpdate(IEEE, 0, nil)
	addUpdate(Castagnoli, math.MaxUint32, []byte{})
	addUpdate(IEEE, 0, []byte("123456789"))

	if got := simpleUpdate(123, nil, nil); got != 123 {
		t.Fatal("empty update should ignore a nil table")
	}
	fmt.Fprintln(&rows, "1 0 0 123|123")
	func() {
		defer func() {
			if recover() == nil {
				t.Error("nonempty update on nil table did not panic")
			}
		}()
		simpleUpdate(123, nil, []byte{1})
	}()
	fmt.Fprintln(&rows, "1 0 0 123 1|panic")

	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			poly := rng.Uint32()
			addTable(poly, rng.IntN(256))
			input := make([]byte, rng.IntN(33))
			for i := range input {
				input[i] = byte(rng.Uint32())
			}
			addUpdate(poly, rng.Uint32(), input)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC32_GENERIC_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
