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
)

type fixtureRow struct {
	Key     [16]byte
	Nonce   []byte
	Output  [16]byte
	Initial [16]byte
	Cipher  [16]byte
}

func number(data []byte) *big.Int { return new(big.Int).SetBytes(data) }

// ghashBlock uses the reflected representation of the GCM field.
func ghashBlock(x, key [16]byte) [16]byte {
	var result [16]byte
	for _, octet := range x {
		for bit := 7; bit >= 0; bit-- {
			if octet&(1<<bit) != 0 {
				for i := range result {
					result[i] ^= key[i]
				}
			}
			reduce := key[15]&1 != 0
			for i := 15; i > 0; i-- {
				key[i] = key[i]>>1 | key[i-1]<<7
			}
			key[0] >>= 1
			if reduce {
				key[0] ^= 0xe1
			}
		}
	}
	return result
}

func counter(key [16]byte, nonce []byte) [16]byte {
	var output [16]byte
	if len(nonce) == 12 {
		copy(output[:], nonce)
		output[15] = 1
		return output
	}
	for i := 0; i < len(nonce); i += 16 {
		for j, b := range nonce[i:min(i+16, len(nonce))] {
			output[j] ^= b
		}
		output = ghashBlock(output, key)
	}
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(nonce))*8)
	for i, b := range length {
		output[8+i] ^= b
	}
	return ghashBlock(output, key)
}

func run() error {
	var input bytes.Buffer
	var fixture []fixtureRow
	record := func(key, initial [16]byte, nonce []byte) {
		output := counter(key, nonce)
		cipher := output
		if len(nonce) == 12 {
			copy(cipher[12:15], initial[12:15])
		}
		fmt.Fprintln(&input, number(key[:]), len(nonce), number(nonce), number(initial[:]))
		fixture = append(fixture, fixtureRow{key, nonce, output, initial, cipher})
	}
	for length := range 33 {
		record([16]byte{}, [16]byte{12: 0x11, 13: 0x22, 14: 0x33, 15: 0x44}, make([]byte, length))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			var key, initial [16]byte
			nonce := make([]byte, random.Intn(33))
			random.Read(key[:])
			random.Read(nonce)
			copy(initial[:], key[:])
			record(key, initial, nonce)
		}
	}
	f, err := os.CreateTemp("", "golean-derive-counter-*")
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
	if err := os.Setenv("GOLEAN_GCM_DERIVE_COUNTER", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanDeriveCounterGeneric", "difftest/crypto/internal/fips140/aes/gcm/derive-counter-generic/testdata/counter_test.go"); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanDeriveCounter", "difftest/crypto/internal/fips140/aes/gcm/derive-counter-generic/testdata/cipher_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-gcm-derive-counter", len(fixture), &input) {
		want := fmt.Sprintf("%s %s", number(fixture[i].Output[:]), number(fixture[i].Cipher[:]))
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d Go and Lean GCM initial counters matched\n", len(fixture))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
