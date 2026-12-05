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
	appendCase := func(size, r, w, sticky, lastByte, lastRune, n, length, chunk, idle, terminal int) {
		fmt.Fprintln(&input, size, r, w, sticky, lastByte, lastRune, n, length, chunk, idle, terminal)
		cases++
	}
	for _, size := range []int{1, 2, 4, 16} {
		for _, r := range []int{0, size} {
			for _, request := range []int{0, 1, size - 1, size, size + 1} {
				for _, idle := range []int{0, 99, 100, 101} {
					for terminal := range 5 {
						for pending := range 3 {
							appendCase(size, r, size, pending, 255, 4, request, size, 1, idle, terminal)
						}
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := 1 + random.IntN(32)
			w := random.IntN(size + 1)
			appendCase(size, random.IntN(w+1), w, random.IntN(4), random.IntN(257)-1,
				random.IntN(6)-1, random.IntN(50), random.IntN(49), 1+random.IntN(32),
				random.IntN(5), random.IntN(5))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-bufio-reader-bytes-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_BUFIO_READER_BYTES_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("bufio", "TestGoLeanReaderBytes", "difftest/bufio/reader-bytes/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-bufio-reader-bytes", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic reader fixtures matched for all three declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
