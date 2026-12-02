package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math/bits"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixtureRow struct {
	Key      []byte
	Enc, Dec []uint32
}

func multiply(a, b byte) byte {
	var product byte
	for b != 0 {
		if b&1 != 0 {
			product ^= a
		}
		top := a&0x80 != 0
		a <<= 1
		if top {
			a ^= 0x1b
		}
		b >>= 1
	}
	return product
}

func substitution() [256]byte {
	var result [256]byte
	for a := range result {
		var inverse byte
		for b := 1; b < 256; b++ {
			if multiply(byte(a), byte(b)) == 1 {
				inverse = byte(b)
				break
			}
		}
		result[a] = inverse ^ bits.RotateLeft8(inverse, 1) ^ bits.RotateLeft8(inverse, 2) ^
			bits.RotateLeft8(inverse, 3) ^ bits.RotateLeft8(inverse, 4) ^ 0x63
	}
	return result
}

// reference expands using byte operations, then derives the inverse
// schedule by multiplying middle columns by the inverse AES matrix.
func reference(key []byte, sbox [256]byte) ([]uint32, []uint32) {
	nk := len(key) / 4
	count := 4 * (nk + 7)
	stream := make([]byte, count*4)
	copy(stream, key)
	rcon := byte(1)
	for offset := len(key); offset < len(stream); offset += 4 {
		block := [4]byte(stream[offset-4 : offset])
		switch {
		case offset%len(key) == 0:
			block = [4]byte{sbox[block[1]] ^ rcon, sbox[block[2]], sbox[block[3]], sbox[block[0]]}
			rcon = multiply(rcon, 2)
		case nk == 8 && offset%len(key) == 16:
			for i, b := range block {
				block[i] = sbox[b]
			}
		}
		for i, b := range block {
			stream[offset+i] = stream[offset-len(key)+i] ^ b
		}
	}
	enc, dec := make([]uint32, count), make([]uint32, count)
	coefficients := [4]byte{14, 11, 13, 9}
	for i := range count {
		enc[i] = binary.BigEndian.Uint32(stream[4*i:])
		source := count - 4*(i/4+1) + i%4
		column := [4]byte(stream[4*source:])
		if i >= 4 && i < count-4 {
			var mixed [4]byte
			for r := range mixed {
				for c, b := range column {
					mixed[r] ^= multiply(b, coefficients[(c-r+4)%4])
				}
			}
			column = mixed
		}
		dec[i] = binary.BigEndian.Uint32(column[:])
	}
	return enc, dec
}

func render(words ...[]uint32) string {
	var result []string
	for _, block := range words {
		for _, word := range block {
			result = append(result, strconv.FormatUint(uint64(word), 10))
		}
	}
	return strings.Join(result, " ")
}

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	sbox := substitution()
	record := func(key []byte) {
		words := make([]uint32, len(key)/4)
		for i := range words {
			words[i] = binary.BigEndian.Uint32(key[4*i:])
		}
		fmt.Fprintln(&input, render(words))
		enc, dec := reference(key, sbox)
		fixture = append(fixture, fixtureRow{key, enc, dec})
	}
	for _, size := range []int{16, 24, 32} {
		key := make([]byte, size)
		for i := range key {
			key[i] = byte(i)
		}
		record(key)
		record(make([]byte, size))
		record(bytes.Repeat([]byte{0xff}, size))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key := make([]byte, 16+8*(i%3))
			random.Read(key)
			record(key)
		}
	}
	f, err := os.CreateTemp("", "golean-expand-key-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(fixture)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_AES_EXPAND_KEY", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanExpandKeyGeneric", "difftest/crypto/internal/fips140/aes/expand-key-generic/testdata/expand_test.go"); err != nil {
		return err
	}
	switch runtime.GOARCH {
	case "amd64", "arm64":
		if err := check.TestInPackage(
			"crypto/internal/fips140/aes",
			"TestGoLeanExpandKeyAsm",
			"difftest/crypto/internal/fips140/aes/expand-key-generic/testdata/expand_asm_test.go",
		); err != nil {
			return err
		}
	}
	for i, got := range check.LeanRows("godiff-aes-expand-key-generic", len(fixture), &input) {
		row := fixture[i]
		if want := fmt.Sprintf("%d %s", len(row.Key)/4+6, render(row.Enc, row.Dec)); got != want {
			return fmt.Errorf("row %d key %x: Lean %q, want %q", i, row.Key, got, want)
		}
	}
	fmt.Printf("%d Go and Lean AES key expansions matched per entry point\n", len(fixture))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
