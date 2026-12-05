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
	const dir = "difftest/sync/runtime-semrelease/testdata/"
	var input, goInput bytes.Buffer
	var expected []uint32
	appendCase := func(count uint32, handoff bool, skipframes int) {
		fmt.Fprintln(&input, count)
		fmt.Fprintln(&goInput, count, handoff, skipframes)
		expected = append(expected, count+1)
	}
	for _, count := range []uint32{0, 1, 2, 1 << 31, math.MaxUint32 - 1, math.MaxUint32} {
		for _, handoff := range []bool{false, true} {
			for skipframes := range 3 {
				appendCase(count, handoff, skipframes)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(random.Uint32(), random.Uint32N(2) == 1, random.IntN(3))
		}
	}
	for i, got := range check.LeanRows("godiff-sync-runtime-semrelease", len(expected), &input) {
		want := strconv.FormatUint(uint64(expected[i]), 10)
		if got != want+" "+want {
			return fmt.Errorf("row %d: Lean returned %q, want %s for both adapters", i, got, want)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-runtime-semrelease-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_SEMRELEASE_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("sync", "TestGoLeanRuntimeSemrelease", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		return err
	}
	const internalDir = "difftest/internal/sync/runtime-semrelease/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanInternalRuntimeSemrelease", internalDir+"export_test.go", internalDir+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic Go and Lean semaphore release profiles matched per adapter\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
