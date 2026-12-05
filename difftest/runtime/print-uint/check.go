package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Value uint64
	Want  string
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-uint-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(value uint64) error {
		want := strconv.FormatUint(value, 10)
		fmt.Fprintln(&wire, value)
		wants = append(wants, want)
		return enc.Encode(fixture{value, want})
	}
	for value := uint64(0); value <= 512; value++ {
		if err := add(value); err != nil {
			return err
		}
	}
	for power := uint64(10); ; power *= 10 {
		for _, value := range []uint64{power - 1, power, power + 1} {
			if err := add(value); err != nil {
				return err
			}
		}
		if power > math.MaxUint64/10 {
			break
		}
	}
	for _, value := range []uint64{math.MaxInt64, math.MaxInt64 + 1, math.MaxUint64 - 1, math.MaxUint64} {
		if err := add(value); err != nil {
			return err
		}
	}

	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			if err := add(rng.Uint64()); err != nil {
				return err
			}
		}
	}

	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_UINT", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_UINT")
	const test = "difftest/runtime/print-uint/testdata/print_uint_test.go"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintUint", test, "difftest/runtime/print-uint/testdata/capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-uint", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d boundary and seeded unsigned integer renderings.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
