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
	Word    uint64
	Keys    [16]uint64
	Decrypt bool
	Model   string
}

func run() error {
	var input bytes.Buffer
	var rows []profile
	record := func(word uint64, keys [16]uint64, decrypt bool) {
		mode := 0
		if decrypt {
			mode = 1
		}
		fmt.Fprint(&input, mode, " ", word)
		for _, k := range keys {
			fmt.Fprint(&input, " ", k)
		}
		fmt.Fprintln(&input)
		rows = append(rows, profile{Word: word, Keys: keys, Decrypt: decrypt})
	}
	for i := range 64 {
		var keys [16]uint64
		keys[i%16] = uint64(1) << i
		record(uint64(1)<<i, keys, false)
		record(uint64(1)<<i, keys, true)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var keys [16]uint64
			for j := range keys {
				keys[j] = random.Uint64()
			}
			record(random.Uint64(), keys, i%2 == 0)
		}
	}
	validation := []string{
		"crypto/des: input not full block",
		"crypto/des: output not full block",
		"crypto/des: invalid buffer overlap",
	}
	fmt.Fprintln(&input, "2 7 0 1")
	fmt.Fprintln(&input, "2 8 7 1")
	fmt.Fprintln(&input, "2 8 8 1")
	for i, model := range check.LeanRows("godiff-des-crypt-block", len(rows)+len(validation), &input) {
		if i < len(rows) {
			rows[i].Model = model
		} else if want := validation[i-len(rows)]; model != want {
			return fmt.Errorf("validation row %d: Lean %q, want %q", i-len(rows), model, want)
		}
	}
	f, err := os.CreateTemp("", "golean-des-crypt-block-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_DES_CRYPT_BLOCK", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/des", "TestGoLeanDESCryptBlock", "difftest/crypto/des/crypt-block/testdata/block_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean DES block profiles matched\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
