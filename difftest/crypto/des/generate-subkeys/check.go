package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type profile struct {
	Key   []byte
	Model string
}

func run() error {
	reference := []byte{0x13, 0x34, 0x57, 0x79, 0x9b, 0xbc, 0xdf, 0xf1}
	keys := [][]byte{reference, append(bytes.Clone(reference), 1, 2), bytes.Repeat([]byte{0xff}, 8)}
	for length := range 9 {
		keys = append(keys, make([]byte, length))
	}
	for bit := range 64 {
		key := make([]byte, 8)
		key[bit/8] = 1 << (bit % 8)
		keys = append(keys, key)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			length := 8
			if i%4 == 0 {
				length = random.Intn(13)
			}
			key := make([]byte, length)
			random.Read(key)
			keys = append(keys, key)
		}
	}
	var wire bytes.Buffer
	for _, key := range keys {
		fmt.Fprint(&wire, 0)
		for _, b := range key {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	f, err := os.CreateTemp("", "golean-des-generate-subkeys-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	rows := make([]profile, len(keys))
	for i, model := range check.LeanRows("godiff-des-generate-subkeys", len(keys), &wire) {
		rows[i] = profile{keys[i], model}
	}
	encodeErr := gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_DES_GENERATE_SUBKEYS", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/des", "TestGoLeanDESGenerateSubkeys", "difftest/crypto/des/generate-subkeys/testdata/subkeys_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean DES subkey profiles matched\n", len(keys))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
