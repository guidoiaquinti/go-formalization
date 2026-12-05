package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	const dir = "difftest/sync/runtime-semacquire/testdata/"
	var input, goInput bytes.Buffer
	input.WriteString("0\n")
	expected := []string{"wait"}
	appendCase := func(count uint32) {
		fmt.Fprintln(&input, count)
		fmt.Fprintln(&goInput, count)
		expected = append(expected, strconv.FormatUint(uint64(count-1), 10))
	}
	for _, count := range []uint32{1, 2, 1 << 31, math.MaxUint32 - 1, math.MaxUint32} {
		appendCase(count)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(random.Uint32N(math.MaxUint32) + 1)
		}
	}
	for i, got := range check.LeanRows("godiff-sync-runtime-semacquire", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-runtime-semacquire-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_SEMACQUIRE_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("sync", "TestGoLeanRuntimeSemacquire", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic Go and Lean semaphore acquisition profiles matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
