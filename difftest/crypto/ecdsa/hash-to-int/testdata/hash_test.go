package ecdsa

import (
	"bufio"
	"bytes"
	"crypto/elliptic"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestGoLeanHashToInt(t *testing.T) {
	dir := os.Getenv("GOLEAN_ECDSA_HASH_TO_INT")
	input, err := os.Create(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.Create(filepath.Join(dir, "output"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	wire, expected := bufio.NewWriter(input), bufio.NewWriter(output)
	record := func(curve elliptic.Curve, hash []byte) {
		t.Helper()
		bits := curve.Params().N.BitLen()
		// Treat the entire digest as a bit string, retaining its original width.
		want := new(big.Int).SetBytes(hash)
		want.Rsh(want, uint(max(0, len(hash)*8-bits)))
		got := hashToInt(hash, curve)
		if got.Cmp(want) != 0 {
			t.Fatalf("order width %d hash %x: got %x, want %x", bits, hash, got, want)
		}
		fmt.Fprint(wire, bits)
		for _, b := range hash {
			fmt.Fprint(wire, " ", b)
		}
		fmt.Fprintln(wire)
		fmt.Fprintln(expected, want)
	}
	custom := func(bits int) elliptic.Curve {
		n := new(big.Int)
		if bits > 0 {
			n.SetBit(n, bits-1, 1)
		}
		return &elliptic.CurveParams{N: n}
	}
	for _, curve := range []elliptic.Curve{custom(0), custom(1), custom(7), custom(8), custom(9), custom(17),
		elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		width := (curve.Params().N.BitLen() + 7) / 8
		for _, size := range []int{0, max(0, width-1), width, width + 1} {
			record(curve, bytes.Repeat([]byte{0xff}, size))
			record(curve, bytes.Repeat([]byte{0x01}, size))
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			hash := make([]byte, random.Intn(100))
			random.Read(hash)
			record(custom(random.Intn(650)), hash)
		}
	}
	for _, writer := range []*bufio.Writer{wire, expected} {
		if err := writer.Flush(); err != nil {
			t.Fatal(err)
		}
	}
}
