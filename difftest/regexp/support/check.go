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
	for byte := range 256 {
		for _, kind := range []int{1, 2, 3, 4, 5, 6, 13, 14, 15, 16, 17, 18, 19} {
			appendCase(byte, -1, -2147483648, byte%8, byte%22-1, kind, byte%7, 0xfffd, 0x10ffff, 65)
		}
	}
	runes := []int{0, 65, 127, 128, 2047, 2048, 0xfffd, 0x10000, 0x10ffff}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			pick := func() int { return runes[random.IntN(len(runes))] }
			appendCase(random.IntN(256), int(int32(random.Uint32())), int(int32(random.Uint32())),
				random.IntN(12), random.IntN(31)-1, 1+random.IntN(19), random.IntN(11), pick(), pick(), pick())
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-support-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_SUPPORT_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpSupport", "difftest/regexp/support/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-support", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp support fixtures matched for all five declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
