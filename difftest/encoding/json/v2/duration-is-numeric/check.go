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
	bases := []uint64{0, 1, 2, 1000, 1000000, 1000000000, 8600, 8601, 8602, math.MaxUint64}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20000 {
			bases = append(bases, rng.Uint64())
		}
	}

	var wire, fixture bytes.Buffer
	excluded := map[uint64]bool{0: true, 8601: true}
	for _, base := range bases {
		fmt.Fprintln(&wire, base)
		fmt.Fprintln(&fixture, base, !excluded[base])
	}
	for i, got := range check.LeanRows("godiff-jsonv2-duration-numeric", len(bases), &wire) {
		if want := !excluded[bases[i]]; got != strconv.FormatBool(want) {
			return fmt.Errorf("base %d: Lean %q, expected %t", bases[i], got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-duration-numeric-*")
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
	if err := os.Setenv("GOLEAN_DURATION_NUMERIC", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanDurationNumeric", "difftest/encoding/json/v2/duration-is-numeric/testdata/numeric_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
