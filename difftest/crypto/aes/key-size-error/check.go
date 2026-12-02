package main

import (
	"bytes"
	"crypto/aes"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	sizes := []int{math.MinInt, math.MinInt + 1, -101, -100, -99, -10, -9, -1,
		0, 1, 9, 10, 15, 16, 17, 23, 24, 25, 31, 32, 33, 99, 100, 101, math.MaxInt - 1, math.MaxInt}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			sizes = append(sizes, int(random.Uint64()))
		}
	}
	var wire bytes.Buffer
	for _, size := range sizes {
		fmt.Fprintf(&wire, "%d %d\n", strconv.IntSize, size)
	}
	if err := checkInternal(wire.Bytes()); err != nil {
		log.Fatal(err)
	}
	for i, model := range check.LeanRows("godiff-aes-key-size-error", len(sizes), &wire) {
		size := sizes[i]
		actual := aes.KeySizeError(size).Error()
		expected := fmt.Sprintf("crypto/aes: invalid key size %d", size)
		if model != expected+"|"+expected || actual != expected {
			log.Fatalf("KeySizeError(%d): Go %q, Lean %q, want %q", size, actual, model, expected)
		}
	}
	fmt.Printf("%d Go and Lean AES key size errors matched per package\n", len(sizes))
}

func checkInternal(wire []byte) error {
	f, err := os.CreateTemp("", "golean-aes-key-size-error-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(wire)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_AES_KEY_SIZE_ERROR", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanAESKeySizeError", "difftest/crypto/aes/key-size-error/testdata/internal_error_test.go")
}
