package crc64

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanCrc64Slicing(t *testing.T) {
	var rows strings.Builder
	fmt.Fprint(&rows, "0|")
	// The package test is run in a fresh process. Call the initializer
	// directly before any public table access.
	if slicing8TableISO != nil || slicing8TableECMA != nil {
		t.Fatal("slicing tables initialized before their first use")
	}
	buildSlicing8Tables()
	if slicing8TableISO == nil || slicing8TableECMA == nil || slicing8TableISO == slicing8TableECMA {
		t.Fatal("initializer did not set distinct predefined tables")
	}
	for i, fixture := range []struct {
		poly  uint64
		table *[8]Table
	}{{ISO, slicing8TableISO}, {ECMA, slicing8TableECMA}} {
		for layer := range 8 {
			for index := range 256 {
				remainder := uint64(bits.Reverse8(byte(index))) << 56
				divisor := bits.Reverse64(fixture.poly)
				for range 8 * (layer + 1) {
					top := remainder >> 63
					remainder = (remainder << 1) ^ ((0 - top) & divisor)
				}
				want := bits.Reverse64(remainder)
				got := fixture.table[layer][index]
				if got != want {
					t.Fatalf("predefined polynomial %#x layer %d index %d: got %#x want %#x", fixture.poly, layer, index, got, want)
				}
				if i != 0 || layer != 0 || index != 0 {
					rows.WriteByte(' ')
				}
				fmt.Fprint(&rows, got)
			}
		}
	}
	rows.WriteByte('\n')
	observe := func(source Table) {
		table := makeSlicingBy8Table(&source)
		for index, word := range source {
			if index != 0 {
				rows.WriteByte(' ')
			}
			fmt.Fprint(&rows, word)
		}
		rows.WriteByte('|')
		if table[0] != source || &table[0] == &source {
			t.Fatal("first slicing row did not copy the table")
		}
		for layer, values := range table {
			for index, got := range values {
				want := source[index]
				for range layer {
					want = source[byte(want)] ^ (want / 256)
				}
				if got != want {
					t.Fatalf("layer %d index %d: got %#x want %#x", layer, index, got, want)
				}
				if layer != 0 || index != 0 {
					rows.WriteByte(' ')
				}
				fmt.Fprint(&rows, got)
			}
		}
		rows.WriteByte('\n')
	}
	for _, source := range []Table{{}, {0x0123456789abcdef}, {^uint64(0)}} {
		observe(source)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 8 {
			var source Table
			for i := range source {
				source[i] = random.Uint64()
			}
			observe(source)
		}
	}
	var diagonal Table
	for i := range diagonal {
		diagonal[i] = uint64(i) * 0x0101010101010101
	}
	observe(diagonal)
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC64_SLICING_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
