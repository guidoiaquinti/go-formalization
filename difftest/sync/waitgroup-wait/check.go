package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	const dir = "difftest/sync/waitgroup-wait/testdata/"
	var input strings.Builder
	var goInput bytes.Buffer
	input.WriteString("0 0 0 0\n")
	expected := []string{"panic nil"}
	appendCase := func(count, waiters uint32) {
		fmt.Fprintln(&goInput, count, waiters)
		state := uint64(count)<<32 | uint64(waiters)
		if count == 0 {
			fmt.Fprintln(&input, 1, count, waiters, state)
			expected = append(expected, fmt.Sprintf("immediate %d", waiters))
		} else {
			fmt.Fprintln(&input, 1, count, waiters, state+1)
			expected = append(expected, fmt.Sprintf("acquired %d true", waiters+1))
		}
	}
	for _, count := range []uint32{0, 1, 2, math.MaxInt32} {
		for _, waiters := range []uint32{0, 1, 2, math.MaxInt32 - 1} {
			appendCase(count, waiters)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(random.Uint32N(1<<31), random.Uint32N(math.MaxInt32))
		}
	}
	for _, waiters := range []uint32{1, 2, 8} {
		fmt.Fprintln(&input, 1, 1, waiters-1, 0)
		expected = append(expected, fmt.Sprintf("acquired %d false", waiters))
	}
	for i, got := range check.LeanRows("godiff-sync-waitgroup-wait", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-waitgroup-wait-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_WAITGROUP_WAIT_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("sync", "TestGoLeanWaitGroupWait", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic Go and Lean Wait profiles matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
