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

func run() error {
	values := []int{math.MinInt, -1, 0, 1, 8, 16, math.MaxInt}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			values = append(values, int(random.Uint64()))
		}
	}
	var wire bytes.Buffer
	fmt.Fprintln(&wire, 0)
	for _, size := range values {
		fmt.Fprintln(&wire, 1, size, ^size)
	}
	f, err := os.CreateTemp("", "golean-gcm-fallback-nonce-size-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(wire.Bytes())
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_GCM_FALLBACK_NONCE_SIZE", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanGCMFallbackNonceSize", "difftest/crypto/cipher/gcm-fallback-nonce-size/testdata/nonce_size_test.go"); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanGCMNonceSize", "difftest/crypto/cipher/gcm-fallback-nonce-size/testdata/internal_nonce_size_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-gcm-fallback-nonce-size", len(values)+1, &wire) {
		want := "panic|panic|panic|panic"
		if i != 0 {
			nonce := strconv.Itoa(values[i-1])
			tag := strconv.Itoa(^values[i-1])
			want = nonce + "|" + tag + "|" + nonce + "|" + tag
		}
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d Go and Lean GCM metadata profiles matched per method\n", len(values)+1)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
