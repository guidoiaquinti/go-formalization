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
	const dir = "difftest/sync/runtime-semacquire-rwmutex-r/testdata/"
	var input, goInput bytes.Buffer
	input.WriteString("0 0\n0 1\n")
	expected := []string{"sync.RWMutex.RLock false | sync.RWMutex.Lock false | sync.Mutex.Lock false", "sync.RWMutex.RLock true | sync.RWMutex.Lock true | sync.Mutex.Lock true"}
	appendCase := func(count uint32, lifo bool, skipframes int) {
		tag := 0
		if lifo {
			tag = 1
		}
		fmt.Fprintln(&input, count, tag)
		fmt.Fprintln(&goInput, count, lifo, skipframes)
		remaining := strconv.FormatUint(uint64(count-1), 10)
		expected = append(expected, remaining+" | "+remaining+" | "+remaining)
	}
	for _, count := range []uint32{1, 2, 1 << 31, math.MaxUint32 - 1, math.MaxUint32} {
		for _, lifo := range []bool{false, true} {
			for skipframes := range 3 {
				appendCase(count, lifo, skipframes)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(random.Uint32N(math.MaxUint32)+1, random.Uint32N(2) == 1, random.IntN(3))
		}
	}
	for i, got := range check.LeanRows("godiff-sync-runtime-semacquire-rwmutex-r", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-runtime-semacquire-rwmutex-r-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_SEMACQUIRE_RWMUTEX_R_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("sync", "TestGoLeanRuntimeSemacquireRWMutexAdapters", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		return err
	}
	const internalDir = "difftest/internal/sync/runtime-semacquire-mutex/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanRuntimeSemacquireMutex", internalDir+"export_test.go", internalDir+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic Go and Lean semaphore acquisition profiles per mutex adapter matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
