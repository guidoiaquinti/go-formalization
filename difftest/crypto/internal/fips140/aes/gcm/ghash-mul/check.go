package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input, fixture bytes.Buffer
	var expected []string
	record := func(x, y uint32) {
		var want uint64
		for i := range 32 {
			if y&(uint32(1)<<i) != 0 {
				want ^= uint64(x) << i
			}
		}
		fmt.Fprintln(&input, x, y)
		fmt.Fprintln(&fixture, x, y, want)
		expected = append(expected, strconv.FormatUint(want, 10))
	}
	for i := range 32 {
		for j := range 32 {
			record(uint32(1)<<i, uint32(1)<<j)
		}
	}
	record(0, ^uint32(0))
	record(^uint32(0), 0)
	record(^uint32(0), ^uint32(0))
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			record(random.Uint32(), random.Uint32())
		}
	}

	f, err := os.CreateTemp("", "golean-aes-ghash-mul-*")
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
	if err := os.Setenv("GOLEAN_GHASH_MUL", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanGhashMul", "difftest/crypto/internal/fips140/aes/gcm/ghash-mul/testdata/mul_test.go"); err != nil {
		return err
	}
	for row, got := range check.LeanRows("godiff-aes-ghash-mul", len(expected), &input) {
		if got != expected[row] {
			return fmt.Errorf("row %d: Lean %q, want %q", row, got, expected[row])
		}
	}
	fmt.Printf("%d Go and Lean carry-less GHASH products matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
