package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixtureRow struct {
	Key, Message []byte
	Tag          [16]byte
}

func number(block [16]byte) *big.Int { return new(big.Int).SetBytes(block[:]) }

func double(block [16]byte) [16]byte {
	value := number(block)
	value.Lsh(value, 1)
	if value.Bit(128) != 0 {
		value.Xor(value, new(big.Int).SetBit(big.NewInt(0x87), 128, 1))
	}
	var result [16]byte
	value.FillBytes(result[:])
	return result
}

// oracle splits the message into a nonempty sequence, marks the final
// block, and records the AES inputs and outputs used to compute the tag.
func oracle(block cipher.Block, message []byte) (first, second, tag [16]byte, trace [][16]byte) {
	var zero, encrypted [16]byte
	block.Encrypt(encrypted[:], zero[:])
	first = double(encrypted)
	second = double(first)
	count := max(1, (len(message)+15)/16)
	for i := range count {
		var chunk [16]byte
		copied := copy(chunk[:], message[16*i:])
		if i == count-1 {
			key := first
			if copied != 16 {
				chunk[copied] = 0x80
				key = second
			}
			for j := range chunk {
				chunk[j] ^= key[j]
			}
		}
		for j := range chunk {
			chunk[j] ^= tag[j]
		}
		block.Encrypt(tag[:], chunk[:])
		trace = append(trace, chunk, tag)
	}
	return
}

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	record := func(key, message []byte) error {
		block, err := aes.NewCipher(key)
		if err != nil {
			return err
		}
		first, second, tag, trace := oracle(block, message)
		fmt.Fprint(&input, len(message), " ", number(first), " ", number(second))
		for pos := 0; pos < len(message); pos += 16 {
			var chunk [16]byte
			copy(chunk[:], message[pos:])
			fmt.Fprint(&input, " ", number(chunk))
		}
		for _, chunk := range trace {
			fmt.Fprint(&input, " ", number(chunk))
		}
		fmt.Fprintln(&input)
		fixture = append(fixture, fixtureRow{key, message, tag})
		return nil
	}
	for _, size := range []int{16, 24, 32} {
		for length := range 65 {
			if err := record(make([]byte, size), make([]byte, length)); err != nil {
				return err
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key, message := make([]byte, 16+8*(i%3)), make([]byte, random.Intn(65))
			random.Read(key)
			random.Read(message)
			if err := record(key, message); err != nil {
				return err
			}
		}
	}
	f, err := os.CreateTemp("", "golean-cmac-mac-*")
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
	if err := os.Setenv("GOLEAN_CMAC_MAC", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanCMACMAC", "difftest/crypto/internal/fips140/aes/gcm/cmac-mac/testdata/mac_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-cmac-mac", len(fixture), &input) {
		want := number(fixture[i].Tag).String()
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d Go and Lean CMAC tags matched\n", len(fixture))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
