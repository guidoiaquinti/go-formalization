package main

import (
	"bytes"
	"crypto/aes"
	"encoding/binary"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixtureRow struct {
	Key           []byte
	Input, Output [16]byte
}

func renderWords(data []byte) string {
	words := make([]string, len(data)/4)
	for i := range words {
		words[i] = strconv.FormatUint(uint64(binary.BigEndian.Uint32(data[4*i:])), 10)
	}
	return strings.Join(words, " ")
}

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	var expected []string
	record := func(key []byte, plaintext [16]byte, known string) error {
		block, err := aes.NewCipher(key)
		if err != nil {
			return err
		}
		row := fixtureRow{Key: key, Input: plaintext}
		block.Encrypt(row.Output[:], plaintext[:])
		if known != "" && hex.EncodeToString(row.Output[:]) != known {
			return fmt.Errorf("known-answer mismatch for %d-bit key: %x", 8*len(key), row.Output)
		}
		plain, encrypted := renderWords(plaintext[:]), renderWords(row.Output[:])
		fmt.Fprintln(&input, plain, encrypted, renderWords(key))
		expected = append(expected, encrypted+"|"+plain)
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
		if err := record(key, plaintext, answer); err != nil {
			return err
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key := make([]byte, 16+8*(i%3))
			random.Read(key)
			random.Read(plaintext[:])
			if err := record(key, plaintext, ""); err != nil {
				return err
			}
		}
	}
	f, err := os.CreateTemp("", "golean-encrypt-block-generic-*")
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
	if err := os.Setenv("GOLEAN_AES_ENCRYPT_GENERIC", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanEncryptGeneric", "difftest/crypto/internal/fips140/aes/encrypt-block-generic/testdata/encrypt_test.go"); err != nil {
		return err
	}
	switch runtime.GOARCH {
	case "amd64", "arm64":
		if err := check.TestInPackage(
			"crypto/internal/fips140/aes",
			"TestGoLeanEncryptAsm",
			"difftest/crypto/internal/fips140/aes/encrypt-block-generic/testdata/encrypt_asm_test.go",
		); err != nil {
			return err
		}
	}
	for i, got := range check.LeanRows("godiff-aes-encrypt-block-generic", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean generic AES cases matched per direction\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
