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
	const dir = "difftest/sync/waitgroup-add/testdata/"
	var input, goInput bytes.Buffer
	input.WriteString("0 0 0 0\n")
	expected := []string{"nil"}
	appendCase := func(count int32, waiters uint32, delta int) {
		next := count + int32(delta)
		remaining, released := waiters, uint32(0)
		outcome := "done"
		switch {
		case next < 0:
			outcome = "negative"
		case count == 0 && waiters != 0 && delta > 0:
			outcome = "misuse"
		case next == 0:
			remaining, released = 0, waiters
		}
		want := fmt.Sprintf("%s %d %d %d", outcome, next, remaining, released)
		fmt.Fprintln(&input, 1, count, waiters, delta)
		fmt.Fprintln(&goInput, count, waiters, delta, want)
		expected = append(expected, want)
	}
	deltas := []int{math.MinInt32, -2, -1, 0, 1, 2, math.MaxInt32}
	if strconv.IntSize == 64 {
		word := int64(1) << 32
		deltas = append(deltas, int(-word-1), int(-word), int(word), int(word+1))
	}
	for _, count := range []int32{math.MinInt32, -1, 0, 1, 2, 64, math.MaxInt32} {
		for _, waiters := range []uint32{0, 1, 2, 64} {
			for _, delta := range deltas {
				appendCase(count, waiters, delta)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			count := int32(random.Uint32())
			delta := int(int32(random.Uint32()))
			appendCase(count, random.Uint32N(65), delta)
		}
	}
	for i, got := range check.LeanRows("godiff-sync-waitgroup-add", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-waitgroup-add-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_WAITGROUP_ADD_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("sync", "TestGoLeanWaitGroupAdd", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic Go and Lean Add profiles matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
