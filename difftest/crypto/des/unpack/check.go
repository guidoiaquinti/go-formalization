package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func expectedUnpack(word uint64) uint64 {
	var result uint64
	for group, lane := range []int{4, 0, 5, 1, 6, 2, 7, 3} {
		for bit := range 8 {
			if word&(uint64(1)<<(6*group+bit)) != 0 {
				result |= uint64(1) << (8*lane + bit)
			}
		}
	}
	return result
}

func run() error {
	words := []uint64{0, 1<<48 - 1, 3 << 48, math.MaxUint64}
	for bit := range 64 {
		words = append(words, uint64(1)<<bit)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			words = append(words, random.Uint64())
		}
	}
	var wire, fixture bytes.Buffer
	for _, word := range words {
		fmt.Fprintln(&wire, word)
		fmt.Fprintln(&fixture, word, expectedUnpack(word))
	}
	f, err := os.CreateTemp("", "golean-des-unpack-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(fixture.Bytes())
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_DES_UNPACK", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/des", "TestGoLeanDESUnpack", "difftest/crypto/des/unpack/testdata/unpack_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-des-unpack", len(words), &wire) {
		want := strconv.FormatUint(expectedUnpack(words[i]), 10)
		if got != want {
			return fmt.Errorf("unpack(%#x): Lean %q, want %s", words[i], got, want)
		}
	}
	fmt.Printf("%d Go and Lean DES unpack profiles matched\n", len(words))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
