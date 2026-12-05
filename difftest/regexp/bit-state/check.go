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
	for _, inst := range []int{0, 1, 4, 499, 500, 501} {
		for _, end := range []int{0, 1, 6, 7} {
			for _, cap := range []int{0, 1, 4} {
				for mode := range 4 {
					appendCase(mode%2, inst, end, mode, cap, cap, cap, cap, 3, end, mode/2, mode%2,
						0, -1+mode%2, mode%2, 1)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			end := random.IntN(8)
			appendCase(random.IntN(2), random.IntN(24), end, random.IntN(8), random.IntN(8),
				random.IntN(8), random.IntN(8), random.IntN(8), random.IntN(6), random.IntN(end+1),
				random.IntN(2), random.IntN(2), int(random.Uint32()&0x7fffffff), random.IntN(3)-1,
				random.IntN(2), random.IntN(3))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-bit-state-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_BIT_STATE_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpBitState", "difftest/regexp/bit-state/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-bit-state", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp backtracking fixtures matched for all seven declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
