package main

import (
	"bytes"
	"crypto/aes"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixtureRow struct {
	Key           []byte
	Input, Output [16]byte
	Suffix        int
}

func number(data []byte) *big.Int { return new(big.Int).SetBytes(data) }

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	var expected []string
	record := func(key []byte, plaintext [16]byte, suffix int, known string) error {
		block, err := aes.NewCipher(key)
		if err != nil {
			return err
		}
		row := fixtureRow{Key: key, Input: plaintext, Suffix: suffix}
		block.Encrypt(row.Output[:], plaintext[:])
		if known != "" && hex.EncodeToString(row.Output[:]) != known {
			return fmt.Errorf("known-answer mismatch for %d-bit key: %x", 8*len(key), row.Output)
		}
		fmt.Fprintln(&input, len(key), number(plaintext[:]), number(row.Output[:]), suffix)
		dest := append(row.Output[:], bytes.Repeat([]byte{0xa5}, suffix)...)
		value := number(dest).String()
		plain := append(plaintext[:], bytes.Repeat([]byte{0xa5}, suffix)...)
		expected = append(expected, value+"|true|"+value+"|false|"+number(plain).String()+"|false|true|true")
		fixture = append(fixture, row)
		return nil
	}
	plaintext := [16]byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	known := []string{
		"69c4e0d86a7b0430d8cdb78070b4c55a",
		"dda97ca4864cdfe06eaf70a0ec0d7191",
		"8ea2b7ca516745bfeafc49904b496089",
	}
	for i, answer := range known {
		key := make([]byte, 16+8*i)
		for j := range key {
			key[j] = byte(j)
		}
		if err := record(key, plaintext, i, answer); err != nil {
			return err
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key := make([]byte, 16+8*(i%3))
			random.Read(key)
			random.Read(plaintext[:])
			if err := record(key, plaintext, i%5, ""); err != nil {
				return err
			}
		}
	}
	for _, profile := range []struct {
		src, dst int
		message  string
	}{
		{15, 15, "crypto/aes: input not full block"},
		{15, 16, "crypto/aes: input not full block"},
		{16, 15, "crypto/aes: output not full block"},
		{16, 16, "crypto/aes: invalid buffer overlap"},
	} {
		fmt.Fprintln(&input, -1, profile.src, profile.dst, 1)
		want := profile.message + "|false"
		expected = append(expected, want+"|"+want)
	}
	f, err := os.CreateTemp("", "golean-encrypt-block-internal-*")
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
	if err := os.Setenv("GOLEAN_AES_ENCRYPT_INTERNAL", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanEncryptInternal", "difftest/crypto/internal/fips140/aes/encrypt-block-internal/testdata/encrypt_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-encrypt-block-internal", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d successful profiles per entry point and %d rejections per checked method matched\n", len(fixture), len(expected)-len(fixture))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
