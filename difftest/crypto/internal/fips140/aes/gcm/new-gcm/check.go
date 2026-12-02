package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func expectedResult(dest, key, nonce, tag int) string {
	switch {
	case tag < 12 || tag > 16:
		return "tag"
	case nonce <= 0:
		return "nonce"
	case dest == 0 || key == 0:
		return "nil"
	default:
		return fmt.Sprintf("%d %d %d", key, nonce, tag)
	}
}

func run() error {
	var input bytes.Buffer
	var expected []string
	add := func(dest, key, nonce, tag int) {
		fmt.Fprintln(&input, dest, key, nonce, tag)
		expected = append(expected, expectedResult(dest, key, nonce, tag)+"|"+expectedResult(1, key, nonce, tag))
	}
	for dest := range 2 {
		for _, key := range []int{0, 16, 24, 32} {
			for _, nonce := range []int{math.MinInt, -1, 0, 1, 12, math.MaxInt} {
				for _, tag := range []int{math.MinInt, 11, 12, 13, 14, 15, 16, 17, math.MaxInt} {
					add(dest, key, nonce, tag)
				}
			}
		}
	}
	keys := []int{0, 16, 24, 32}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			add(random.Intn(2), keys[random.Intn(len(keys))], int(random.Uint64()), random.Intn(9)+10)
		}
	}
	f, err := os.CreateTemp("", "golean-fips-aes-new-gcm-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(input.Bytes())
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_FIPS_AES_NEW_GCM", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanFIPSAESNewGCM", "difftest/crypto/internal/fips140/aes/gcm/new-gcm/testdata/new_gcm_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-fips-aes-new-gcm", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean GCM cases matched per GCM constructor\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
