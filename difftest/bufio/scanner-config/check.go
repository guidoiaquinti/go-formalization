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
	for called := range 2 {
		for reader := range 2 {
			for split := range 4 {
				for _, capacity := range []int{-1, 0, 1, 16} {
					for _, maximum := range []int{-1, 0, 1, 16, 65536} {
						for sticky := range 4 {
							appendCase(reader, split, 3-split, maximum, 1, 3, sticky, 99, called, called,
								16, capacity, max(0, capacity-1), capacity, max(0, capacity-1))
						}
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			capacity := random.IntN(33) - 1
			tokenCap := random.IntN(33) - 1
			old := random.IntN(33) - 1
			end := random.IntN(max(0, old) + 1)
			appendCase(random.IntN(2), random.IntN(4), random.IntN(4), random.IntN(65538)-1,
				random.IntN(end+1), end, random.IntN(4), random.IntN(101), random.IntN(2), random.IntN(2),
				old, capacity, random.IntN(max(0, capacity)+1), tokenCap, random.IntN(max(0, tokenCap)+1))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-bufio-scanner-config-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_BUFIO_SCANNER_CONFIG_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("bufio", "TestGoLeanScannerConfig", "difftest/bufio/scanner-config/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-bufio-scanner-config", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic scanner fixtures matched for all six declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
