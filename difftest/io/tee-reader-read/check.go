package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input, goInput strings.Builder
	var rows []string
	record := func(n, rerr, written, werr int) {
		start := len(rows) % 256
		wantN, wantTag := n, rerr
		if n > 0 && werr != 0 {
			wantN, wantTag = written, werr
		}
		fmt.Fprintf(&input, "%d %d %d %d %d\n", n, rerr, written, werr, start)
		fmt.Fprintf(&goInput, "%d %d %d %d %d %d %d\n", n, rerr, written, werr, start, wantN, wantTag)
		rows = append(rows, fmt.Sprintf("%d %d", wantN, wantTag))
	}
	for rerr := range 3 {
		record(0, rerr, 0, 3)
		record(1, rerr, 1, 0)
		record(1, rerr, 1, 3)
		record(1, rerr, 0, 3)
		record(2, rerr, 1, 0) // Observed behavior even for a writer's invalid short success.
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			n, rerr := random.IntN(96), random.IntN(3)
			written, werr := n, 0
			if random.IntN(2) == 1 {
				written, werr = random.IntN(n+1), 3
			}
			record(n, rerr, written, werr)
		}
	}
	for i, got := range check.LeanRows("godiff-io-tee-reader-read", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	dir, err := os.MkdirTemp("", "golean-tee-read-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TEE_READ_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TEE_READ_INPUT")
	const fixture = "difftest/io/tee-reader-read/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanTeeRead", fixture+"export_test.go", fixture+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d teeReader.Read cases matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
