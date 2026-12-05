package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	const dir = "difftest/sync/runtime-randn/testdata/"
	var input, goInput bytes.Buffer
	var expected []uint32
	appendCase := func(word, bound uint32) {
		fmt.Fprintln(&input, word, bound)
		fmt.Fprintln(&goInput, bound)
		high, _ := bits.Mul32(word, bound)
		expected = append(expected, high)
	}
	for _, word := range []uint32{0, 1, 1 << 31, math.MaxUint32} {
		for _, bound := range []uint32{0, 1, 2, 3, 4, 1 << 31, math.MaxUint32} {
			appendCase(word, bound)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(random.Uint32(), random.Uint32())
		}
	}
	for i, got := range check.LeanRows("godiff-sync-runtime-randn", len(expected), &input) {
		if got != strconv.FormatUint(uint64(expected[i]), 10) {
			return fmt.Errorf("row %d: Lean returned %q, want %d", i, got, expected[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-runtime-randn-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_RANDN_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("sync", "TestGoLeanRuntimeRandn", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d live Go range checks and supplied-word Lean product checks passed\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
