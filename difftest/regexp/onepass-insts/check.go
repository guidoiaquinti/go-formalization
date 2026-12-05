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
	appendCase(0, 0, 65, 66, 65, 0, 0, 0)
	for opcode := range 256 {
		for flavor := range 8 {
			appendCase(opcode, flavor, 233, 65, 65, flavor%2, flavor%3, flavor%2,
				0, 2, 1, 65, 0, 3, 0, 66, 8, 3, 0, 67, 4, 0, 0, 68)
			appendCase(opcode, flavor, 65, 65533, 90, 1, 2, 0,
				1, 1, 3, 65, 0, 0, 2, 66, 9, 3, 0, 67, 4, 0, 0, 68)
		}
	}
	runes := []int{0, 65, 66, 90, 97, 122, 233, 65533, 0x10000, 0x10ffff}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			pick := func() int { return runes[random.IntN(len(runes))] }
			row := []int{random.IntN(256), random.IntN(8), pick(), pick(), pick(), random.IntN(2), random.IntN(3), random.IntN(2)}
			size := 1 + random.IntN(6)
			for range size {
				row = append(row, random.IntN(11), random.IntN(size), random.IntN(size), pick())
			}
			appendCase(row...)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-onepass-insts-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_ONEPASS_INSTS_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpOnePassInsts", "difftest/regexp/onepass-insts/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-onepass-insts", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp one-pass fixtures matched for all five declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
