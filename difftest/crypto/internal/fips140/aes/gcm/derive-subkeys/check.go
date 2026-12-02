package main

import (
	"bytes"
	"crypto/aes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixtureRow struct {
	Key                     []byte
	Previous, First, Second [16]byte
	NewFirst, NewSecond     [16]byte
}

func double(block [16]byte) [16]byte {
	value := new(big.Int).SetBytes(block[:])
	value.Lsh(value, 1)
	if value.Bit(128) != 0 {
		polynomial := new(big.Int).SetBit(big.NewInt(0x87), 128, 1)
		value.Xor(value, polynomial)
	}
	var result [16]byte
	value.FillBytes(result[:])
	return result
}

func render(blocks ...[16]byte) string {
	var values []string
	for _, block := range blocks {
		for _, b := range block {
			values = append(values, strconv.Itoa(int(b)))
		}
	}
	return strings.Join(values, " ")
}

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	expected := []string{"nil|nil"}
	fmt.Fprintln(&input, -1)
	record := func(key []byte, previous [16]byte) error {
		cipher, err := aes.NewCipher(key)
		if err != nil {
			return err
		}
		var encrypted [16]byte
		cipher.Encrypt(encrypted[:], previous[:])
		first := double(encrypted)
		second := double(first)
		var zero, encryptedZero [16]byte
		cipher.Encrypt(encryptedZero[:], zero[:])
		newFirst := double(encryptedZero)
		newSecond := double(newFirst)
		fmt.Fprintln(&input, render(encrypted, encryptedZero))
		fixture = append(fixture, fixtureRow{key, previous, first, second, newFirst, newSecond})
		constructed := render(newFirst, newSecond)
		expected = append(expected, render(first, second)+"|"+constructed+"|"+constructed)
		return nil
	}
	for _, size := range []int{16, 24, 32} {
		if err := record(make([]byte, size), [16]byte{}); err != nil {
			return err
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key := make([]byte, 16+8*(i%3))
			var previous [16]byte
			random.Read(key)
			random.Read(previous[:])
			if err := record(key, previous); err != nil {
				return err
			}
		}
	}
	f, err := os.CreateTemp("", "golean-cmac-subkeys-*")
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
	if err := os.Setenv("GOLEAN_CMAC_SUBKEYS", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanCMACDeriveSubkeys", "difftest/crypto/internal/fips140/aes/gcm/derive-subkeys/testdata/subkeys_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-cmac-derive-subkeys", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d derivations and %d cases per constructor matched in Go and Lean\n", len(fixture), len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
