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
	appendCase := func(eof, length, nonNil int, storage []byte) {
		fmt.Fprint(&input, eof, " ", length, " ", nonNil)
		for _, x := range storage {
			fmt.Fprint(&input, " ", x)
		}
		fmt.Fprintln(&input)
		cases++
	}
	for eof := range 2 {
		appendCase(eof, 0, 0, nil)
		for _, storage := range [][]byte{{}, {'x'}, {'\n'}, {'\r'}, {'\r', '\n'}, {'x', '\r', '\r', '\n', 'z'}, {255, '\n', 0}, {0, 255, '\r'}} {
			for length := 0; length <= len(storage); length++ {
				appendCase(eof, length, 1, storage)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			capacity := random.IntN(33)
			storage := make([]byte, capacity)
			for i := range storage {
				switch random.IntN(4) {
				case 0:
					storage[i] = '\n'
				case 1:
					storage[i] = '\r'
				default:
					storage[i] = byte(random.Uint32())
				}
			}
			appendCase(random.IntN(2), random.IntN(capacity+1), 1, storage)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-bufio-scan-lines-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_BUFIO_SCAN_LINES_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("bufio", "TestGoLeanScanLines", "difftest/bufio/scan-lines/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-bufio-scan-lines", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic split fixtures matched for all three declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
