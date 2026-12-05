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
	for _, capacity := range []int{-1, 0, 1, 4, 16} {
		for _, maximum := range []int{-1, 0, 1, 4, 32} {
			for split := range 9 {
				for _, idle := range []int{0, 100, 101} {
					for _, sticky := range []int{0, 1, 2} {
						end := max(0, capacity)
						appendCase(capacity, end/2, end, maximum, sticky, 100, 0, 0, 7, 1,
							idle, split%6, split, split-2, split, 1)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			capacity := random.IntN(33) - 1
			end := random.IntN(max(0, capacity) + 1)
			appendCase(capacity, random.IntN(end+1), end, random.IntN(65)-1, random.IntN(4),
				random.IntN(102), random.IntN(2), random.IntN(4)/3, random.IntN(34), 1+random.IntN(9),
				random.IntN(4), random.IntN(6), random.IntN(9), random.IntN(40)-3, random.IntN(9), random.IntN(2))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-bufio-scanner-loop-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_BUFIO_SCANNER_LOOP_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("bufio", "TestGoLeanScannerLoop", "difftest/bufio/scanner-loop/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-bufio-scanner-loop", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic scanner fixtures matched for all three declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
