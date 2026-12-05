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

func run() error {
	vectors, err := os.CreateTemp("", "golean-runtime-error-format-")
	if err != nil {
		return err
	}
	defer os.Remove(vectors.Name())
	defer vectors.Close()
	encoder := json.NewEncoder(vectors)
	var input strings.Builder
	var wants []string
	add := func(row, want string) {
		fmt.Fprintln(&input, row)
		wants = append(wants, want)
	}
	add("a|nil|interface {}||int||same", "interface conversion: interface {} is nil, not int")
	add("a|named|||runtime_test.formatTarget||same", "interface conversion: interface is nil, not runtime_test.formatTarget")
	add("a|mismatch|interface {}|int|string||same", "interface conversion: interface {} is int, not string")
	add("a|missing||string|runtime_test.formatTarget|Do|same", "interface conversion: string is not runtime_test.formatTarget: missing method Do")
	add("a|scopes|interface {}|runtime_test.formatToken|runtime_test.formatToken||same", "interface conversion: interface {} is runtime_test.formatToken, not runtime_test.formatToken (types from different scopes)")
	add("a|packages|interface {}|rand.Rand|rand.Rand||different", "interface conversion: interface {} is rand.Rand, not rand.Rand (types from different packages)")
	for _, text := range []string{"", "division by zero", " café ", "runtime error: repeated", "control\tseparator"} {
		add("e|"+text, "runtime error: "+text)
		add("p|"+text, text)
	}
	number := func(size int, value uint64) {
		digits := strconv.FormatUint(value, 10)
		add(fmt.Sprintf("i|%d|%d", size, value), fmt.Sprintf("%d:%s", size-len(digits), digits))
	}
	for _, size := range []int{20, 21, 64} {
		for _, value := range []uint64{0, 1, 8, 9, math.MaxUint64 - 1, math.MaxUint64} {
			number(size, value)
		}
		for power := uint64(10); ; power *= 10 {
			for _, value := range []uint64{power - 1, power, power + 1} {
				number(size, value)
			}
			if power > math.MaxUint64/10 {
				break
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			number(20+rng.IntN(45), rng.Uint64())
		}
	}

	rows := strings.Split(strings.TrimSuffix(input.String(), "\n"), "\n")
	for i, row := range rows {
		if err := encoder.Encode([2]string{row, wants[i]}); err != nil {
			return err
		}
	}
	if err := vectors.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_FORMAT_VECTORS", vectors.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_FORMAT_VECTORS")
	const dir = "difftest/runtime/error-format/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanErrorFormat", dir+"export_test.go", dir+"error_format_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-error-format", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("%s: Lean = %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic and seeded error-format rows.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
