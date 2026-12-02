package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"runtime"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	switch runtime.GOARCH {
	case "amd64", "arm64", "ppc64", "ppc64le":
	default:
		fmt.Println("AES assembly schedule accessor is unavailable on", runtime.GOARCH)
		return nil
	}
	values := []int{math.MinInt, -2, 15, math.MaxInt}
	for rounds := -1; rounds <= 14; rounds++ {
		values = append(values, rounds)
	}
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
	f, err := os.CreateTemp("", "golean-aes-encryption-key-schedule-*")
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
	if err := os.Setenv("GOLEAN_AES_ENCRYPTION_KEY_SCHEDULE", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanEncryptionKeySchedule", "difftest/crypto/internal/fips140/aes/encryption-key-schedule/testdata/schedule_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-encryption-key-schedule", len(values)+1, &wire) {
		want := "panic"
		if i != 0 {
			length := int(uint(values[i-1])*4 + 4)
			if length >= 0 && length <= 60 {
				var result bytes.Buffer
				for word := 1; word <= length; word++ {
					fmt.Fprintf(&result, "%d,", word)
				}
				want = result.String()
				if length == 0 {
					want = "empty"
				}
			}
		}
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d Go and Lean AES schedule view profiles matched\n", len(values)+1)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
