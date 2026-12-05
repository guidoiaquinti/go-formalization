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
	Include0x bool
	MinDigits int
	Value     uint64
	Want      string
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-hex-options-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(include0x bool, minDigits int, value uint64) error {
		digits := strconv.FormatUint(value, 16)
		want := digits
		if minDigits > len(digits) {
			want = strings.Repeat("0", minDigits-len(digits)) + digits
		}
		prefix := 0
		if include0x {
			prefix = 1
			want = "0x" + want
		}
		fmt.Fprintln(&wire, prefix, minDigits, value)
		wants = append(wants, want)
		return enc.Encode(fixture{include0x, minDigits, value, want})
	}
	widths := []int{math.MinInt, -1, 0, 1, 2, 4, 8, 15, 16, 17, 97, 98}
	values := []uint64{0, 1, math.MaxUint64}
	for shift := 4; shift < 64; shift += 4 {
		power := uint64(1) << shift
		values = append(values, power-1, power, power+1)
	}
	for _, include0x := range []bool{false, true} {
		for _, width := range widths {
			for _, value := range values {
				if err := add(include0x, width, value); err != nil {
					return err
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			if err := add(rng.Uint64()&1 == 1, rng.IntN(101)-2, rng.Uint64()); err != nil {
				return err
			}
		}
	}

	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_HEX_OPTIONS", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_HEX_OPTIONS")
	const test = "difftest/runtime/print-hex-options/testdata/print_hex_options_test.go"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintHexOptions", test, "difftest/runtime/print-hex-options/testdata/capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-hex-options", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d boundary and seeded hexadecimal renderings.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
