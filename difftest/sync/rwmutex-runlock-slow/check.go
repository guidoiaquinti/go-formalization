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
	const dir = "difftest/sync/rwmutex-runlock-slow/testdata/"
	var input strings.Builder
	var goInput bytes.Buffer
	var expected []string
	appendCase := func(r, waiters int32) {
		fmt.Fprintln(&input, r, waiters)
		if r == -1 || r == -(1<<30)-1 {
			expected = append(expected, "fatal")
			return
		}
		next, release := waiters-1, waiters == 1
		fmt.Fprintln(&goInput, r, waiters, next, release)
		expected = append(expected, fmt.Sprintf("%d %t", next, release))
	}
	for _, r := range []int32{math.MinInt32, -(1 << 30) - 2, -(1 << 30) - 1, -(1 << 30), -2, -1, 0, math.MaxInt32} {
		for _, waiters := range []int32{math.MinInt32, -1, 0, 1, 2, math.MaxInt32} {
			appendCase(r, waiters)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(int32(random.Uint32()), int32(random.Uint32()))
		}
	}
	for i, got := range check.LeanRows("godiff-sync-rwmutex-runlock-slow", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-rwmutex-runlock-slow-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RW_MUTEX_RUNLOCK_SLOW_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("sync", "TestGoLeanRWMutexRUnlockSlow", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic Lean slow-unlock profiles matched; Go checked all nonfatal rows and both fatal reader counts\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
