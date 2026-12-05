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
	file, err := os.CreateTemp("", "golean-runtime-print-float64-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(bits uint64) error {
		want := strconv.FormatFloat(math.Float64frombits(bits), 'g', -1, 64)
		fmt.Fprintln(&wire, bits)
		wants = append(wants, want)
		return enc.Encode(fixture{bits, want})
	}
	for exponent := uint64(0); exponent < 2048; exponent++ {
		for _, sign := range []uint64{0, 1 << 63} {
			for _, fraction := range []uint64{0, 1, (1 << 51) - 1, 1 << 51, (1 << 52) - 1} {
				if err := add(sign | exponent<<52 | fraction); err != nil {
					return err
				}
			}
		}
	}
	for _, value := range []float64{0.00009999999999, 0.0001, 999999, 1000000} {
		for _, neighbor := range []float64{math.Nextafter(value, 0), value, math.Nextafter(value, math.Inf(1))} {
			if err := add(math.Float64bits(neighbor)); err != nil {
				return err
			}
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
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_FLOAT64", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_FLOAT64")
	const test = "difftest/runtime/print-float64/testdata/print_float64_test.go"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintFloat64", test, "difftest/runtime/print-float64/testdata/capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-float64", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d boundary and seeded binary64 renderings.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
