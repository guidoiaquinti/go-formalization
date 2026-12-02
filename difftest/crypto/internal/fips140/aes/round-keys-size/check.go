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
	values := []int{math.MinInt, -1, 0, 10, 12, 14, math.MaxInt}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			values = append(values, int(random.Uint64()))
		}
	}
	var wire bytes.Buffer
	fmt.Fprintln(&wire, 0)
	for _, size := range values {
		fmt.Fprintln(&wire, 1, size, strconv.IntSize)
	}
	f, err := os.CreateTemp("", "golean-aes-round-keys-size-*")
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
	if err := os.Setenv("GOLEAN_AES_ROUND_KEYS_SIZE", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanRoundKeysSize", "difftest/crypto/internal/fips140/aes/round-keys-size/testdata/size_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-round-keys-size", len(values)+1, &wire) {
		want := "panic"
		if i != 0 {
			want = strconv.Itoa(int(uint(values[i-1])*4 + 4))
		}
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d Go and Lean AES round-key-size profiles matched\n", len(values)+1)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
