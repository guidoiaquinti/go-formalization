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
	Value int64
	Want  string
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-int-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(value int64) error {
		want := strconv.FormatInt(value, 10)
		fmt.Fprintln(&wire, value)
		wants = append(wants, want)
		return enc.Encode(fixture{value, want})
	}
	for value := int64(-256); value <= 256; value++ {
		if err := add(value); err != nil {
			return err
		}
	}
	for power := int64(10); ; power *= 10 {
		for delta := int64(-1); delta <= 1; delta++ {
			if err := add(power + delta); err != nil {
				return err
			}
			if err := add(-power - delta); err != nil {
				return err
			}
		}
		if power > math.MaxInt64/10 {
			break
		}
	}
	for _, value := range []int64{math.MinInt64, math.MinInt64 + 1, math.MaxInt64 - 1, math.MaxInt64} {
		if err := add(value); err != nil {
			return err
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			if err := add(int64(rng.Uint64())); err != nil {
				return err
			}
		}
	}

	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_INT", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_INT")
	const test = "difftest/runtime/print-int/testdata/print_int_test.go"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintInt", test, "difftest/runtime/print-int/testdata/capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-int", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d boundary and seeded signed integer renderings.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
