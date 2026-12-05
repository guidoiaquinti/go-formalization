package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	cases := 0
	appendCase := func(fields ...int) {
		for i, n := range fields {
			if i != 0 {
				input.WriteByte(' ')
			}
			fmt.Fprint(&input, n)
		}
		input.WriteByte('\n')
		cases++
	}
	for found := range 2 {
		for slot, target := range []int{128, 512, 2048, 16384, 18} {
			for _, sparse := range []int{0, target - 1, target, target + 1} {
				for _, need := range []int{0, 2, 3} {
					appendCase(found, slot, 18, need, 1, 2, 2, sparse, 1, -1, 1, 1)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			capacity := random.IntN(10)
			slot := random.IntN(2) * 4
			appendCase(random.IntN(2), slot, random.IntN(33), random.IntN(12), random.IntN(capacity+1),
				capacity, random.IntN(4), random.IntN(24), random.IntN(24), random.IntN(3)-1, random.IntN(2), random.IntN(2))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-machine-cache-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_MACHINE_CACHE_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpMachineCache", "difftest/regexp/machine-cache/testdata/probe_test.go"); err != nil {
		return err
	}
	goOutput, err := os.ReadFile(output)
	if err != nil {
		return err
	}
	expected := strings.Split(strings.TrimSuffix(string(goOutput), "\n"), "\n")
	if len(expected) != cases {
		return fmt.Errorf("Go returned %d rows, want %d", len(expected), cases)
	}
	fixtures := strings.Split(input.String(), "\n")
	for i, got := range check.LeanRows("godiff-regexp-machine-cache", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp cache fixtures matched for both declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
