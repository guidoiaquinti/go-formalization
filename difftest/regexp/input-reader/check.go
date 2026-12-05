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
	for initial := -1; initial <= 2; initial++ {
		for atEnd := range 2 {
			for failure := range 3 {
				for useNil := range 2 {
					for nilKey := range 2 {
						appendCase(initial, atEnd, initial, initial+1, initial+4,
							65, 1, failure, 0xfffd, 3, 0, 0x1f642, 4, 1, useNil, nilKey)
						appendCase(initial, atEnd, initial+1, initial, initial+1,
							65, 1, failure, 0xfffd, 3, 0, 0x1f642, 4, 1, useNil, nilKey)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			initial := random.IntN(42) - 2
			row := []int{initial, random.IntN(2), initial + random.IntN(3) - 1, initial + random.IntN(5), initial + random.IntN(9)}
			for range 3 {
				row = append(row, random.IntN(0x110000), random.IntN(4)+1, random.IntN(3))
			}
			appendCase(append(row, random.IntN(2), random.IntN(2))...)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-input-reader-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_INPUT_READER_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpInputReader", "difftest/regexp/input-reader/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-input-reader", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp reader fixtures matched for all five declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
