package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func expectedRounds(word uint32) string {
	const mask = 1<<28 - 1
	word &= mask
	cumulative := [...]uint{1, 2, 4, 6, 8, 10, 12, 14, 15, 17, 19, 21, 23, 25, 27, 28}
	rounds := make([]string, len(cumulative))
	for i, shift := range cumulative {
		rotated := (word<<shift)&mask | word>>(28-shift)
		rounds[i] = strconv.FormatUint(uint64(rotated), 10)
	}
	return strings.Join(rounds, " ")
}

func run() error {
	words := []uint32{0, 1<<28 - 1, 0xf8000000, math.MaxUint32}
	for bit := range 32 {
		words = append(words, uint32(1)<<bit)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			words = append(words, random.Uint32())
		}
	}
	var wire, fixture bytes.Buffer
	expected := make([]string, len(words))
	for i, word := range words {
		expected[i] = expectedRounds(word)
		fmt.Fprintln(&wire, word)
		fmt.Fprintln(&fixture, word, expected[i])
	}
	f, err := os.CreateTemp("", "golean-des-ks-rotate-*")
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
	if err := os.Setenv("GOLEAN_DES_KS_ROTATE", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/des", "TestGoLeanDESKsRotate", "difftest/crypto/des/ks-rotate/testdata/ks_rotate_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-des-ks-rotate", len(words), &wire) {
		if got != expected[i] {
			return fmt.Errorf("ksRotate(%#x): Lean %q, want %q", words[i], got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean DES key rotation profiles matched\n", len(words))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
