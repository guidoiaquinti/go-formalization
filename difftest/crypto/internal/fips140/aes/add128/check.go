package main

import (
	"bytes"
	"encoding/binary"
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
	var expected []string
	mask := new(big.Int).Lsh(big.NewInt(1), 128)
	mask.Sub(mask, big.NewInt(1))
	record := func(lo, hi, x uint64) {
		var counter [16]byte
		binary.BigEndian.PutUint64(counter[:8], hi)
		binary.BigEndian.PutUint64(counter[8:], lo)
		sum := new(big.Int).SetBytes(counter[:])
		sum.Add(sum, new(big.Int).SetUint64(x))
		sum.And(sum, mask)
		sum.FillBytes(counter[:])
		newLo := binary.BigEndian.Uint64(counter[8:])
		newHi := binary.BigEndian.Uint64(counter[:8])
		fmt.Fprintln(&input, lo, hi, x)
		fmt.Fprintln(&fixture, lo, hi, x, newLo, newHi)
		expected = append(expected, fmt.Sprintf("%d %d", newLo, newHi))
	}
	boundaries := []uint64{0, 1, 2, 1 << 63, math.MaxUint64 - 1, math.MaxUint64}
	for _, lo := range boundaries {
		for _, hi := range boundaries {
			for _, x := range boundaries {
				record(lo, hi, x)
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			record(random.Uint64(), random.Uint64(), random.Uint64())
		}
	}

	f, err := os.CreateTemp("", "golean-aes-add128-*")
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
	if err := os.Setenv("GOLEAN_AES_ADD128", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanAESAdd128", "difftest/crypto/internal/fips140/aes/add128/testdata/add128_test.go"); err != nil {
		return err
	}
	for row, got := range check.LeanRows("godiff-aes-add128", len(expected), &input) {
		if got != expected[row] {
			return fmt.Errorf("row %d: Lean %q, want %q", row, got, expected[row])
		}
	}
	fmt.Printf("%d Go and Lean AES counter additions matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
