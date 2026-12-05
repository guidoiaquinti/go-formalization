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
	Value uint32
	Want  string
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-float32-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(bits uint32) error {
		want := strconv.FormatFloat(float64(math.Float32frombits(bits)), 'g', -1, 32)
		fmt.Fprintln(&wire, bits)
		wants = append(wants, want)
		return enc.Encode(fixture{bits, want})
	}
	for exponent := uint32(0); exponent < 256; exponent++ {
		for _, sign := range []uint32{0, 1 << 31} {
			for _, fraction := range []uint32{0, 1, (1 << 22) - 1, 1 << 22, (1 << 23) - 1} {
				if err := add(sign | exponent<<23 | fraction); err != nil {
					return err
				}
			}
		}
	}
	for _, value := range []float32{0.00009999999999, 0.0001, 999999, 1000000} {
		for _, neighbor := range []float32{math.Nextafter32(value, 0), value, math.Nextafter32(value, float32(math.Inf(1)))} {
			if err := add(math.Float32bits(neighbor)); err != nil {
				return err
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			if err := add(rng.Uint32()); err != nil {
				return err
			}
		}
	}

	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_FLOAT32", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_FLOAT32")
	const test = "difftest/runtime/print-float32/testdata/print_float32_test.go"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintFloat32", test, "difftest/runtime/print-float32/testdata/capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-float32", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d boundary and seeded binary32 renderings.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
