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
	for nilReceiver := range 2 {
		for prefix := range 4 {
			for complete := range 2 {
				for longest := range 2 {
					for query := range 6 {
						appendCase(nilReceiver, 0, -1, prefix, complete, longest, query)
						appendCase(nilReceiver, 0, 0, prefix, complete, longest, query)
						appendCase(nilReceiver, 4, 8, prefix, complete, longest, query, 0, 1, 0, 1, 2)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			capacity := random.IntN(21) - 1
			row := []int{random.IntN(8) / 7, random.IntN(24), capacity, random.IntN(4),
				random.IntN(2), random.IntN(2), random.IntN(6)}
			for range random.IntN(max(capacity, 0) + 1) {
				row = append(row, random.IntN(5))
			}
			appendCase(row...)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-metadata-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_METADATA_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpMetadata", "difftest/regexp/metadata/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-metadata", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp metadata fixtures matched for all six declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
