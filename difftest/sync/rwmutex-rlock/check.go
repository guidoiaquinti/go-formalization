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
	const dir = "difftest/sync/rwmutex-rlock/testdata/"
	var input strings.Builder
	var goInput bytes.Buffer
	expected := []string{"panic"}
	input.WriteString("0 0\n")
	appendCase := func(count int32) {
		next := count + 1
		acquire := count < -1 || count == math.MaxInt32
		fmt.Fprintf(&input, "1 %d\n", count)
		fmt.Fprintln(&goInput, count, next, acquire)
		expected = append(expected, fmt.Sprintf("%d %t", next, acquire))
	}
	for _, count := range []int32{math.MinInt32, -(1 << 30), -2, -1, 0, 1, math.MaxInt32 - 1, math.MaxInt32} {
		appendCase(count)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(int32(random.Uint32()))
		}
	}

	for i, got := range check.LeanRows("godiff-sync-rwmutex-rlock", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-rwmutex-rlock-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RW_MUTEX_RLOCK_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("sync", "TestGoLeanRWMutexRLock", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic Go and Lean RLock profiles matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
