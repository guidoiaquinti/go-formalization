package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"math/bits"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

// multiply computes a product in GF(2^8) modulo the AES polynomial.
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

func sbox(value byte) byte {
	// Exponentiation to 254 yields the field inverse, with zero mapped to zero.
	inverse, power := byte(1), value
	for exponent := 254; exponent != 0; exponent >>= 1 {
		if exponent&1 != 0 {
			inverse = multiply(inverse, power)
		}
		power = multiply(power, power)
	}
	return inverse ^ bits.RotateLeft8(inverse, 1) ^ bits.RotateLeft8(inverse, 2) ^
		bits.RotateLeft8(inverse, 3) ^ bits.RotateLeft8(inverse, 4) ^ 0x63
}

func run() error {
	words := []uint32{0, ^uint32(0), 0x001053ff, 0x89abcdef}
	for lane := range 4 {
		for value := range 256 {
			words = append(words, uint32(value)<<(8*lane))
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			words = append(words, random.Uint32())
		}
	}

	fixture, err := os.CreateTemp("", "golean-aes-subw-*")
	if err != nil {
		return err
	}
	defer os.Remove(fixture.Name())
	var input, pairs bytes.Buffer
	expected := make([]string, len(words))
	for i, word := range words {
		var data [4]byte
		binary.BigEndian.PutUint32(data[:], word)
		for j, value := range data {
			data[j] = sbox(value)
		}
		expected[i] = strconv.FormatUint(uint64(binary.BigEndian.Uint32(data[:])), 10)
		fmt.Fprintln(&input, word)
		fmt.Fprintln(&pairs, word, expected[i])
	}
	_, writeErr := pairs.WriteTo(fixture)
	closeErr := fixture.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_AES_SUBW", fixture.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanAESSubw", "difftest/crypto/internal/fips140/aes/subw/testdata/subw_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-subw", len(words), &input) {
		if got != expected[i] {
			return fmt.Errorf("word %#08x: Lean %s, want %s", words[i], got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean AES word substitutions matched\n", len(words))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
