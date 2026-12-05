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
	for oldBytes := -1; oldBytes < 3; oldBytes++ {
		for oldReader := range 3 {
			for bytes := -1; bytes < 3; bytes++ {
				for reader := range 3 {
					for end := range 2 {
						appendCase(oldBytes, 2, oldReader, 19, end, bytes, 1, reader, max(0, bytes), 2)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			bytes, text := random.IntN(21)-1, random.IntN(20)
			appendCase(random.IntN(21)-1, random.IntN(20), random.IntN(3), random.IntN(100)-5,
				random.IntN(2), bytes, text, random.IntN(3), max(0, bytes), 2*text)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-inputs-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_INPUTS_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpInputs", "difftest/regexp/inputs/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-inputs", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp input selection fixtures matched for all five declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
