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
	appendCase := func(size, n, sticky, stringWriter, length, idle, terminal, delegate, delegateCount, delegateError int, plans [5]int) {
		fmt.Fprintln(&input, size, n, sticky, stringWriter, length, idle, terminal, delegate, delegateCount, delegateError, plans[0], plans[1], plans[2], plans[3], plans[4])
		cases++
	}
	for _, size := range []int{1, 2, 4, 16} {
		for _, n := range []int{0, size} {
			for _, length := range []int{0, size - 1, size, size + 1} {
				for _, idle := range []int{0, 99, 100, 101} {
					for terminal := range 4 {
						for delegate := range 2 {
							appendCase(size, n, 0, delegate, length, idle, terminal, delegate, length, terminal%2, [5]int{length % 5})
						}
					}
				}
			}
		}
	}
	for _, size := range []int{1, 2, 4, 16} {
		appendCase(size, 0, 0, 0, 4, 0, 0, 1, 1, 3, [5]int{})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := 1 + random.IntN(32)
			var plans [5]int
			for i := range plans {
				plans[i] = random.IntN(5)
			}
			appendCase(size, random.IntN(size+1), random.IntN(3), random.IntN(2), random.IntN(49),
				random.IntN(8), random.IntN(4), random.IntN(2), random.IntN(49), random.IntN(2), plans)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-bufio-writer-stream-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_BUFIO_WRITER_STREAM_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("bufio", "TestGoLeanWriterStream", "difftest/bufio/writer-stream/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-bufio-writer-stream", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic writer fixtures matched for all three declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
