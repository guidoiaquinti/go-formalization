package ecdh

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func littleEndianWord(b []byte) *big.Int {
	reversed := bytes.Clone(b)
	slices.Reverse(reversed)
	return new(big.Int).SetBytes(reversed)
}

func TestGoLeanX25519ScalarMult(t *testing.T) {
	dir := os.Getenv("GOLEAN_X25519_SCALAR_MULT")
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
	record := func(scalar, point []byte, dstLen int, known []byte) {
		t.Helper()
		dst := bytes.Repeat([]byte{0xa5}, dstLen)
		originalScalar, originalPoint := bytes.Clone(scalar), bytes.Clone(point)
		x25519ScalarMult(dst, scalar, point)
		written := min(dstLen, 32)
		if known != nil && !bytes.Equal(dst[:written], known[:written]) {
			t.Fatalf("known vector: got %x, want prefix of %x", dst, known)
		}
		if !bytes.Equal(dst[written:], bytes.Repeat([]byte{0xa5}, dstLen-written)) ||
			!bytes.Equal(scalar, originalScalar) || !bytes.Equal(point, originalPoint) {
			t.Fatal("scalar multiplication modified an input or destination suffix")
		}
		fmt.Fprintln(wire, littleEndianWord(scalar), littleEndianWord(point), len(point), dstLen)
		fmt.Fprint(expected, "output")
		for _, b := range dst[:written] {
			fmt.Fprint(expected, " ", b)
		}
		fmt.Fprintln(expected)
	}
	scalar, err := hex.DecodeString("77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a")
	if err != nil {
		t.Fatal(err)
	}
	public, err := hex.DecodeString("8520f0098930a754748b7ddcb43ef75a0dbf3a0d26381af4eba4a98eaa9b4e6a")
	if err != nil {
		t.Fatal(err)
	}
	base := [32]byte{9}
	topBit := base
	topBit[31] = 128
	for _, size := range []int{0, 1, 31, 32, 33} {
		record(scalar, base[:], size, public)
	}
	record(scalar, topBit[:], 32, public)
	record(append(bytes.Clone(scalar), 255), base[:], 32, public)
	zero := make([]byte, 32)
	for _, size := range []int{0, 31, 33} {
		record(scalar, bytes.Repeat([]byte{9}, size), 32, zero)
	}
	record(scalar, zero, 32, zero)
	one := [32]byte{1}
	record(scalar, one[:], 32, zero)
	record(nil, base[:], 32, nil)
	record([]byte{255}, base[:], 32, nil)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			var scalar, point [32]byte
			random.Read(scalar[:])
			random.Read(point[:])
			record(scalar[:], point[:], 32, nil)
		}
	}
	// The scalar and point are read before any destination bytes are written.
	for _, aliasScalar := range []bool{false, true} {
		scalarCopy, pointCopy := bytes.Clone(scalar), bytes.Clone(base[:])
		dst := pointCopy
		if aliasScalar {
			dst = scalarCopy
		}
		x25519ScalarMult(dst, scalarCopy, pointCopy)
		if !bytes.Equal(dst, public) {
			t.Fatalf("alias scalar=%t: got %x, want %x", aliasScalar, dst, public)
		}
	}
	if err := wire.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := expected.Flush(); err != nil {
		t.Fatal(err)
	}
}
