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
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixtureRow struct {
	Key, Source, Output []byte
	IV, Next            [16]byte
}

func number(data []byte) string { return new(big.Int).SetBytes(data).String() }

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	var expected []string
	record := func(key []byte, iv [16]byte, plaintext []byte) error {
		block, err := aes.NewCipher(key)
		if err != nil {
			return err
		}
		row := fixtureRow{Key: key, IV: iv, Next: iv, Source: plaintext, Output: make([]byte, len(plaintext))}
		var source, ciphertext, trace []string
		fmt.Fprint(&input, number(iv[:]), " ", len(plaintext)/16)
		for pos := 0; pos < len(plaintext); pos += 16 {
			chunk := plaintext[pos : pos+16]
			word := number(chunk)
			source = append(source, word)
			fmt.Fprint(&input, " ", word)
			var mixed [16]byte
			for i, b := range chunk {
				mixed[i] = b ^ row.Next[i]
			}
			block.Encrypt(row.Next[:], mixed[:])
			copy(row.Output[pos:], row.Next[:])
			ciphertext = append(ciphertext, number(row.Next[:]))
			trace = append(trace, number(mixed[:]), number(row.Next[:]))
		}
		for _, word := range trace {
			fmt.Fprint(&input, " ", word)
		}
		fmt.Fprintln(&input)
		next := number(row.Next[:])
		encrypted := strings.Join(append([]string{next}, ciphertext...), " ")
		decrypted := "empty"
		if len(source) != 0 {
			decrypted = strings.Join(append([]string{next}, source...), " ")
		}
		expected = append(expected, encrypted+"|"+decrypted)
		fixture = append(fixture, row)
		return nil
	}
	for _, size := range []int{16, 24, 32} {
		for blocks := range 5 {
			if err := record(make([]byte, size), [16]byte{0xa5}, make([]byte, blocks*16)); err != nil {
				return err
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key, plaintext := make([]byte, 16+8*(i%3)), make([]byte, 16*random.Intn(5))
			var iv [16]byte
			random.Read(key)
			random.Read(iv[:])
			random.Read(plaintext)
			if err := record(key, iv, plaintext); err != nil {
				return err
			}
		}
	}
	for _, profile := range []struct {
		src, dst, overlap int
		want              string
	}{
		{15, 0, 0, "crypto/cipher: input not full blocks|false"},
		{16, 15, 1, "crypto/cipher: output smaller than input|false"},
		{16, 16, 1, "crypto/cipher: invalid buffer overlap|false"},
		{0, 0, 0, "ok|true"},
		{16, 16, 0, "nil|true"},
	} {
		fmt.Fprintln(&input, -1, profile.src, profile.dst, profile.overlap)
		expected = append(expected, profile.want+"|"+profile.want)
	}
	f, err := os.CreateTemp("", "golean-cbc-enc-generic-*")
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
	if err := os.Setenv("GOLEAN_AES_CBC_ENC_GENERIC", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanCBCEncGeneric", "difftest/crypto/internal/fips140/aes/crypt-blocks-enc-generic/testdata/cbc_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-cbc-enc-generic", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean CBC profiles matched per entry point, plus %d validation profiles per method\n", len(fixture), len(expected)-len(fixture))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
