package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input, fixture bytes.Buffer
	fmt.Fprintln(&input, -1)
	expected := []string{"nil"}
	record := func(offset uint64) {
		rounded := new(big.Int).SetUint64(offset)
		rounded.Add(rounded, big.NewInt(15))
		rounded.Rsh(rounded, 4)
		rounded.Lsh(rounded, 4)
		var stored uint64
		var overflow int
		if rounded.IsUint64() {
			stored = rounded.Uint64()
		} else {
			overflow = 1
		}
		fmt.Fprintln(&input, offset)
		fmt.Fprintln(&fixture, offset, stored, overflow)
		expected = append(expected, fmt.Sprintf("%d %d", stored, overflow))
	}
	for i := uint64(0); i < 32; i++ {
		record(i)
		record(math.MaxUint64 - i)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			record(random.Uint64())
		}
	}
	f, err := os.CreateTemp("", "golean-aes-round-to-block-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := fixture.WriteTo(f)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_AES_ROUND_TO_BLOCK", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanRoundToBlock", "difftest/crypto/internal/fips140/aes/round-to-block/testdata/round_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-round-to-block", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean CTR rounding cases matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
