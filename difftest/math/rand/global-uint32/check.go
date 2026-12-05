package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const casesEnv = "GOLEAN_RAND_GLOBAL_UINT32_CASES"

func compare() error {
	var input strings.Builder
	var expected []string
	add := func(mode int, word uint64) {
		fmt.Fprintf(&input, "%d %d\n", mode, word)
		switch mode {
		case 0:
			expected = append(expected, "panic:0")
		case 3:
			expected = append(expected, "panic:1")
		default:
			expected = append(expected, fmt.Sprintf("%d:1", word/(1<<31)))
		}
	}
	add(0, 0)
	add(3, 0)
	for mode := 1; mode <= 2; mode++ {
		add(mode, 0)
		add(mode, math.MaxInt64)
		for bit := range 63 {
			single := uint64(1) << bit
			for _, word := range []uint64{single - 1, single, single + 1, math.MaxInt64 ^ single} {
				add(mode, word)
			}
		}
	}
	boundaries := len(expected)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			add(1+random.IntN(2), random.Uint64()&math.MaxInt64)
		}
	}

	file, err := os.CreateTemp("", "golean-rand-global-uint32-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	output := bufio.NewWriter(file)
	for i, row := range strings.Split(strings.TrimSuffix(input.String(), "\n"), "\n") {
		if _, err := fmt.Fprintf(output, "%s %s\n", row, expected[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := output.Flush(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv(casesEnv, file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixtures = "difftest/math/rand/global-uint32/testdata/"
	if err := check.TestInPackage("math/rand", "TestGoLeanGlobalUint32",
		fixtures+"bridge_test.go", fixtures+"source_test.go", fixtures+"global_uint32_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-rand-global-uint32", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("math/rand.Uint32: %d boundaries and 51,000 sampled profiles matched Go and Lean (PCG seeds 17, 103, 2027, stream 0)\n", boundaries)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
