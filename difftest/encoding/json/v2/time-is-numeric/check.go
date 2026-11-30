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
	high := uint64(1) << (strconv.IntSize - 1)
	bases := []uint64{0, 1, 1000, 1000000, 1000000000, high - 1, high, high + 1, ^uint64(0)}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20000 {
			bases = append(bases, rng.Uint64())
		}
	}

	var wire, fixture bytes.Buffer
	for _, base := range bases {
		fmt.Fprintln(&wire, strconv.IntSize, uint(base))
		fmt.Fprintln(&fixture, base, uint(base) != 0 && base&high == 0)
	}
	for i, got := range check.LeanRows("godiff-jsonv2-time-numeric", len(bases), &wire) {
		if want := uint(bases[i]) != 0 && bases[i]&high == 0; got != strconv.FormatBool(want) {
			return fmt.Errorf("base %d: Lean %q, expected %t", bases[i], got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-time-numeric-*")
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
	if err := os.Setenv("GOLEAN_TIME_NUMERIC", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanTimeNumeric", "difftest/encoding/json/v2/time-is-numeric/testdata/numeric_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
