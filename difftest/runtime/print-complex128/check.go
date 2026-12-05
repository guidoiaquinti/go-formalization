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
	Real uint64
	Imag uint64
	Want string
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-complex128-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(realBits, imaginaryBits uint64) error {
		value := complex(math.Float64frombits(realBits), math.Float64frombits(imaginaryBits))
		want := strconv.FormatComplex(value, 'g', -1, 128)
		fmt.Fprintln(&wire, realBits, imaginaryBits)
		wants = append(wants, want)
		return enc.Encode(fixture{realBits, imaginaryBits, want})
	}
	boundaries := []uint64{
		0, 1 << 63, 1, 0x000fffffffffffff, 0x0010000000000000,
		math.Float64bits(-1), math.Float64bits(1.0000000000000002),
		math.Float64bits(0.0001), math.Float64bits(999999), math.Float64bits(1000000),
		math.Float64bits(math.MaxFloat64), math.Float64bits(math.Inf(1)),
		math.Float64bits(math.Inf(-1)), 0x7ff0000000000001, 0xfff8000000000000,
	}
	for _, realBits := range boundaries {
		for _, imaginaryBits := range boundaries {
			if err := add(realBits, imaginaryBits); err != nil {
				return err
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			if err := add(rng.Uint64(), rng.Uint64()); err != nil {
				return err
			}
		}
	}

	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_COMPLEX128", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_COMPLEX128")
	const test = "difftest/runtime/print-complex128/testdata/print_complex128_test.go"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintComplex128", test, "difftest/runtime/print-complex128/testdata/capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-complex128", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d boundary and seeded complex128 renderings.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
