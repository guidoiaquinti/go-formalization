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
	Word  uint64
	Seeds [3]uint64
	Model string
}

func run() error {
	var input bytes.Buffer
	var rows []profile
	record := func(word uint64, seeds [3]uint64) {
		fmt.Fprintln(&input, word, seeds[0], seeds[1], seeds[2])
		rows = append(rows, profile{Word: word, Seeds: seeds})
	}
	record(0, [3]uint64{})
	for bit := range 64 {
		word := uint64(1) << bit
		record(word, [3]uint64{word, ^word, 0})
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			record(random.Uint64(), [3]uint64{random.Uint64(), random.Uint64(), random.Uint64()})
		}
	}
	validation := []string{
		"crypto/des: input not full block",
		"crypto/des: output not full block",
		"crypto/des: invalid buffer overlap",
	}
	fmt.Fprintln(&input, "7 0 1")
	fmt.Fprintln(&input, "8 7 1")
	fmt.Fprintln(&input, "8 8 1")
	for i, model := range check.LeanRows("godiff-des-triple-encrypt", len(rows)+len(validation), &input) {
		if i < len(rows) {
			rows[i].Model = model
		} else if want := validation[i-len(rows)]; model != want {
			return fmt.Errorf("validation row %d: Lean %q, want %q", i-len(rows), model, want)
		}
	}
	f, err := os.CreateTemp("", "golean-des-triple-encrypt-*")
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
	if err := os.Setenv("GOLEAN_DES_TRIPLE_ENCRYPT", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/des", "TestGoLeanTripleEncrypt", "difftest/crypto/des/triple-encrypt/testdata/triple_encrypt_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean Triple DES profiles matched per method\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
