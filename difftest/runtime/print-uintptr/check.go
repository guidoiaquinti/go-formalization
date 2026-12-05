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
	MinDigits int
	Value     uint64
	Want      string
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-uintptr-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(minDigits int, value uint64) error {
		digits := strconv.FormatUint(value, 16)
		want := "0x" + digits
		if minDigits > len(digits) {
			want = "0x" + strings.Repeat("0", minDigits-len(digits)) + digits
		}
		fmt.Fprintln(&wire, strconv.IntSize, minDigits, value)
		wants = append(wants, want)
		return enc.Encode(fixture{minDigits, value, want})
	}
	widths := []int{math.MinInt, -1, 0, 1, 2, 4, 8, 15, 16, 17, 97, 98}
	maximum := uint64(^uintptr(0))
	values := []uint64{0, 1, maximum}
	for shift := 4; shift < strconv.IntSize; shift += 4 {
		power := uint64(1) << shift
		values = append(values, power-1, power, power+1)
	}
	for _, width := range widths {
		for _, value := range values {
			if err := add(width, value); err != nil {
				return err
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			if err := add(rng.IntN(101)-2, rng.Uint64()&maximum); err != nil {
				return err
			}
		}
	}

	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_UINTPTR", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_UINTPTR")
	const test = "difftest/runtime/print-uintptr/testdata/print_uintptr_test.go"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintUintptr", test, "difftest/runtime/print-uintptr/testdata/capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-uintptr", len(wants), strings.NewReader(wire.String())) {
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
