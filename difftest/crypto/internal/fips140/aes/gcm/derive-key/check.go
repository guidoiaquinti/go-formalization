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

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixtureRow struct {
	Key     []byte
	Label   byte
	Context [12]byte
	Output  [32]byte
}

func number(data []byte) *big.Int { return new(big.Int).SetBytes(data) }

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	record := func(key []byte, label byte, context [12]byte) error {
		block, err := aes.NewCipher(key)
		if err != nil {
			return err
		}
		var zero, encrypted, subkey [16]byte
		block.Encrypt(encrypted[:], zero[:])
		value := number(encrypted[:])
		value.Lsh(value, 1)
		if value.Bit(128) != 0 {
			value.Xor(value, new(big.Int).SetBit(big.NewInt(0x87), 128, 1))
		}
		value.FillBytes(subkey[:])
		row := fixtureRow{Key: key, Label: label, Context: context}
		fmt.Fprint(&input, label, " ", number(context[:]), " ", number(subkey[:]))
		for i := range 2 {
			message := [16]byte{0, byte(i + 1), label, 0}
			copy(message[4:], context[:])
			for j := range message {
				message[j] ^= subkey[j]
			}
			tag := row.Output[i*16 : (i+1)*16]
			block.Encrypt(tag, message[:])
			fmt.Fprint(&input, " ", number(message[:]), " ", number(tag))
		}
		fmt.Fprintln(&input)
		fixture = append(fixture, row)
		return nil
	}
	for _, size := range []int{16, 24, 32} {
		for label := range 256 {
			if err := record(make([]byte, size), byte(label), [12]byte{}); err != nil {
				return err
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key := make([]byte, 16+8*(i%3))
			var context [12]byte
			random.Read(key)
			random.Read(context[:])
			if err := record(key, byte(random.Intn(256)), context); err != nil {
				return err
			}
		}
	}
	f, err := os.CreateTemp("", "golean-derive-key-*")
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
	if err := os.Setenv("GOLEAN_COUNTER_KDF_DERIVE_KEY", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanCounterKDFDeriveKey", "difftest/crypto/internal/fips140/aes/gcm/derive-key/testdata/derive_key_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-counter-kdf-derive-key", len(fixture), &input) {
		want := number(fixture[i].Output[:]).String()
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d Go and Lean counter KDF outputs matched\n", len(fixture))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
