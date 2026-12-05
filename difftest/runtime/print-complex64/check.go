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
	Real uint32
	Imag uint32
	Want string
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-complex64-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(realBits, imaginaryBits uint32) error {
		value := complex(math.Float32frombits(realBits), math.Float32frombits(imaginaryBits))
		want := strconv.FormatComplex(complex128(value), 'g', -1, 64)
		fmt.Fprintln(&wire, realBits, imaginaryBits)
		wants = append(wants, want)
		return enc.Encode(fixture{realBits, imaginaryBits, want})
	}
	boundaries := []uint32{
		0, 1 << 31, 1, 0x007fffff, 0x00800000,
		math.Float32bits(-1), math.Float32bits(1.0000001),
		math.Float32bits(0.0001), math.Float32bits(999999), math.Float32bits(1000000),
		math.Float32bits(math.MaxFloat32), 0x7f800000,
		0xff800000, 0x7f800001, 0xffc00000,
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
			if err := add(rng.Uint32(), rng.Uint32()); err != nil {
				return err
			}
		}
	}

	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_COMPLEX64", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_COMPLEX64")
	const test = "difftest/runtime/print-complex64/testdata/print_complex64_test.go"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintComplex64", test, "difftest/runtime/print-complex64/testdata/capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-complex64", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d boundary and seeded complex64 renderings.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
