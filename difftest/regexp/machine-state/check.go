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
	for _, before := range []int{-2, -1, 0, 10, 65, 95, 233} {
		for _, after := range []int{-2, -1, 0, 10, 65, 95, 233} {
			for op := range 256 {
				if op%2 == 0 {
					appendCase(before, after, op, 2, 4, op%7-1, 0, 0, 100, 0, 102)
				} else {
					appendCase(before, after, op, 2, 4, op%7-1, 1, 1, 2, 4, 100, 0, 102)
				}
				if op%64 == 0 {
					appendCase(before, after, op, 0, -1, -1, 0, 0, 0, 100)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			capacity := random.IntN(10) - 1
			count := random.IntN(5)
			row := []int{int(int32(random.Uint32())), int(int32(random.Uint32())), random.IntN(256),
				random.IntN(max(capacity, 0) + 1), capacity, random.IntN(12) - 1, random.IntN(2), count}
			for range count {
				capacity := random.IntN(10) - 1
				row = append(row, random.IntN(max(capacity, 0)+1), capacity)
			}
			for j := range random.IntN(6) {
				token := 100 + j
				if random.IntN(2) == 0 {
					token = 0
				}
				row = append(row, token)
			}
			appendCase(row...)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-machine-state-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_MACHINE_STATE_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpMachineState", "difftest/regexp/machine-state/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-machine-state", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp machine fixtures matched for all four declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
