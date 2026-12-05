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
	for cap := range 12 {
		for size := 0; size <= cap; size++ {
			for _, cursor := range []int{0, size, cap, cap + 1} {
				for _, key := range []int{0, cap, max(cap-1, 0), 0x7fffffff} {
					row := []int{size - 1, cap, size, cursor, key}
					for n := range cap {
						row = append(row, n)
					}
					for n := range cap {
						row = append(row, n)
					}
					appendCase(row...)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			cap := random.IntN(21)
			row := []int{random.IntN(22) - 1, cap, random.IntN(cap + 1), random.IntN(cap + 2), random.IntN(cap + 2)}
			for range cap {
				row = append(row, random.IntN(cap+2))
			}
			for range cap {
				row = append(row, random.IntN(cap+2))
			}
			appendCase(row...)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-onepass-queue-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_ONEPASS_QUEUE_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpOnePassQueue", "difftest/regexp/onepass-queue/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-onepass-queue", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp queue fixtures matched for all seven declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
