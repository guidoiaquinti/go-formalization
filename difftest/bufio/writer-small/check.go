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
	appendCase := func(size, n, sticky, stringWriter, value int, r rune, plans [5]int) {
		fmt.Fprintln(&input, size, n, sticky, stringWriter, value, r, plans[0], plans[1], plans[2], plans[3], plans[4])
		cases++
	}
	runes := []rune{-1, 0, 127, 128, 0x7ff, 0x800, 0xd7ff, 0xd800, 0xe000, 0xffff, 0x10000, 0x10ffff, 0x110000}
	for _, size := range []int{1, 2, 3, 4, 5, 16} {
		for _, n := range []int{0, size - 1, size} {
			for sticky := range 3 {
				for writer := range 2 {
					for _, r := range runes {
						for plan := range 5 {
							appendCase(size, n, sticky, writer, 255, r, [5]int{plan, 0, 0, 0, 0})
						}
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			size := 1 + random.IntN(32)
			if i%2 == 0 {
				size = 1 + random.IntN(4)
			}
			r := rune(random.Uint32())
			if i%2 == 0 {
				r = rune(random.IntN(0x110000))
			}
			if i%4 == 0 {
				r = rune(random.IntN(128))
			}
			var plans [5]int
			for i := range plans {
				plans[i] = random.IntN(5)
			}
			appendCase(size, random.IntN(size+1), random.IntN(3), random.IntN(2), random.IntN(256), r, plans)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-bufio-writer-small-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_BUFIO_WRITER_SMALL_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("bufio", "TestGoLeanWriterSmall", "difftest/bufio/writer-small/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-bufio-writer-small", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic writer fixtures matched for all four declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
