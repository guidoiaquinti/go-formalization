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
	for _, left := range [][]int{nil, {0}, {0, 1}, {5, 10, 20, 25}, {0, 0x10ffff}} {
		for _, right := range [][]int{nil, {0}, {0, 1}, {-5, -1, 1, 1}, {6, 9, 10, 12}} {
			for _, text := range []string{"", "text", "é", "a\x00b", "a`b", "\r\n", "\xff", "\t"} {
				row := []int{1, 0, 1, 1, 4, 11, 22, len(left), len(right)}
				row = append(row, left...)
				row = append(row, right...)
				for _, b := range []byte(text) {
					row = append(row, int(b))
				}
				appendCase(row...)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			spans := func() []int {
				var result []int
				low := random.IntN(10) - 4
				for range random.IntN(6) {
					high := low + random.IntN(5)
					result = append(result, low, high)
					low = high + 1 + random.IntN(6)
				}
				return result
			}
			left, right := spans(), spans()
			row := []int{random.IntN(2), random.IntN(4) - 1, random.IntN(2), random.IntN(4), random.IntN(7),
				i, 20000 + i, len(left), len(right)}
			row = append(row, left...)
			row = append(row, right...)
			for range random.IntN(24) {
				b := random.IntN(256)
				if i%2 == 0 {
					b %= 128
				}
				row = append(row, b)
			}
			appendCase(row...)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-onepass-support-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_ONEPASS_SUPPORT_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpOnePassSupport", "difftest/regexp/onepass-support/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-onepass-support", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp one-pass support fixtures matched for all four declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
