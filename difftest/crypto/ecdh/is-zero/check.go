package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	inputs := [][]byte{nil, {}}
	for value := range 256 {
		inputs = append(inputs, []byte{byte(value)})
	}
	for i := range 32 {
		b := make([]byte, 32)
		b[i] = 1
		inputs = append(inputs, b)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			b := make([]byte, 1+random.Intn(65))
			switch i % 3 {
			case 0:
				random.Read(b)
			case 1:
				b[random.Intn(len(b))] = byte(1 + random.Intn(255))
			}
			inputs = append(inputs, b)
		}
	}
	var wire bytes.Buffer
	for _, input := range inputs {
		fmt.Fprint(&wire, 0)
		for _, b := range input {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for i, got := range check.LeanRows("godiff-ecdh-is-zero", len(inputs), &wire) {
		want := strconv.FormatBool(len(bytes.Trim(inputs[i], "\x00")) == 0)
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q for %x", i, got, want, inputs[i])
		}
	}
	f, err := os.CreateTemp("", "golean-ecdh-is-zero-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(inputs)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_ECDH_IS_ZERO", f.Name()); err != nil {
		return err
	}
	for _, pkg := range []string{"crypto/ecdh", "crypto/internal/fips140/ecdh"} {
		if err := check.TestInPackage(pkg, "TestGoLeanIsZero", "difftest/crypto/ecdh/is-zero/testdata/is_zero_test.go"); err != nil {
			return err
		}
	}
	fmt.Printf("%d Go and Lean ECDH zero-check profiles matched per package\n", len(inputs))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
