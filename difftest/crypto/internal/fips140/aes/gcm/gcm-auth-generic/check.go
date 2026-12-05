package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/gcmref"
)

type fixtureRow struct {
	Key, Mask           [16]byte
	Cipher, AAD, Output []byte
}

func number(data []byte) *big.Int { return new(big.Int).SetBytes(data) }

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	record := func(key, mask [16]byte, ciphertext, aad []byte, size int) {
		output := bytes.Repeat([]byte{0xa5}, size)
		if size >= 16 {
			var lengths [16]byte
			binary.BigEndian.PutUint64(lengths[:8], uint64(len(aad))*8)
			binary.BigEndian.PutUint64(lengths[8:], uint64(len(ciphertext))*8)
			hash := gcmref.Hash(key, [][]byte{aad, ciphertext, lengths[:]})
			for i := range hash {
				output[i] = hash[i] ^ mask[i]
			}
		}
		fmt.Fprintln(&input, number(key[:]), number(mask[:]), size,
			len(ciphertext), number(ciphertext), len(aad), number(aad))
		fixture = append(fixture, fixtureRow{key, mask, ciphertext, aad, output})
	}
	for _, size := range []int{0, 15, 16, 17} {
		for _, ciphertext := range []int{0, 15, 16, 17} {
			for _, aad := range []int{0, 15, 16, 17} {
				record([16]byte{0x80}, [16]byte{0xff}, bytes.Repeat([]byte{1}, ciphertext),
					bytes.Repeat([]byte{2}, aad), size)
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var key, mask [16]byte
			random.Read(key[:])
			random.Read(mask[:])
			ciphertext, aad := make([]byte, random.Intn(33)), make([]byte, random.Intn(33))
			random.Read(ciphertext)
			random.Read(aad)
			record(key, mask, ciphertext, aad, 16+i%3)
		}
	}
	f, err := os.CreateTemp("", "golean-gcm-auth-*")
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
	if err := os.Setenv("GOLEAN_GCM_AUTH", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanGCMAuth", "difftest/crypto/internal/fips140/aes/gcm/gcm-auth-generic/testdata/auth_test.go"); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanCipherGCMAuth", "difftest/crypto/internal/fips140/aes/gcm/gcm-auth-generic/testdata/cipher_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-gcm-auth-generic", len(fixture), &input) {
		out := fixture[i].Output
		want := "short"
		if len(out) >= 16 {
			want = number(out).String()
		}
		want = fmt.Sprintf("%s false %s", want, want)
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d Go and Lean GCM authentication cases matched per implementation\n", len(fixture))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
