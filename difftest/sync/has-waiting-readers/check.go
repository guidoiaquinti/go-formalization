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
	const dir = "difftest/sync/has-waiting-readers/testdata/"
	counts := []int32{math.MinInt32, -(1 << 30) - 1, -(1 << 30), -(1 << 30) + 1, -1, 0, 1, math.MaxInt32}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			counts = append(counts, int32(random.Uint32()))
		}
	}

	var input, goInput bytes.Buffer
	for _, count := range counts {
		fmt.Fprintln(&input, count)
		fmt.Fprintln(&goInput, count, count > -(1<<30) && count <= -1)
	}
	for i, got := range check.LeanRows("godiff-sync-has-waiting-readers", len(counts), &input) {
		count := counts[i]
		want := strconv.FormatBool(count > -(1<<30) && count <= -1)
		if got != want {
			return fmt.Errorf("reader count %d: Lean returned %q, want %s", count, got, want)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-has-waiting-readers-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_WAITING_READERS_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("sync", "TestGoLeanHasWaitingReaders",
		dir+"export_test.go", dir+"readers_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean reader counts matched\n", len(counts))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
