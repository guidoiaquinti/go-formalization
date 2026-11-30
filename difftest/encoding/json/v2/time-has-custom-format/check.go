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
	sentinel := uint64(^uint(0))
	bases := []uint64{0, 1, 1000, 1000000, 1000000000, sentinel - 1, sentinel, 1<<32 - 1, 1<<63 - 1}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20000 {
			bases = append(bases, rng.Uint64())
		}
	}

	var wire, fixture bytes.Buffer
	for _, base := range bases {
		fmt.Fprintln(&wire, strconv.IntSize, base)
		fmt.Fprintln(&fixture, base, base == sentinel)
	}
	for i, got := range check.LeanRows("godiff-jsonv2-time-custom-format", len(bases), &wire) {
		if want := bases[i] == sentinel; got != strconv.FormatBool(want) {
			return fmt.Errorf("base %d: Lean %q, expected %t", bases[i], got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-time-custom-format-*")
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
	if err := os.Setenv("GOLEAN_TIME_CUSTOM_FORMAT", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanTimeCustomFormat", "difftest/encoding/json/v2/time-has-custom-format/testdata/custom_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
