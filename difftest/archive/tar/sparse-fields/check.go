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
	var input, profiles strings.Builder
	var rows []string
	add := func(length, capacity, selected, offset, base, step, stored int) {
		row := fmt.Sprintf("%d %d %d %d %d %d %d", length, capacity, selected, offset, base, step, stored)
		maxEntries := length / 24
		sparseStart := selected * 24
		fields := [...]struct{ start, width int }{
			{sparseStart, length - sparseStart}, {maxEntries * 24, 1}, {sparseStart, 12}, {sparseStart + 12, 12},
		}
		results := []string{fmt.Sprint(maxEntries)}
		for _, f := range fields {
			before := byte(base + (f.start+offset%f.width)*step)
			results = append(results, fmt.Sprintf("%d %d %d %d %d", f.start, f.width,
				capacity-f.start, before, ^before))
		}
		unsigned, highCount := 8*32, 0
		for i := range 512 {
			if i < 148 || i >= 156 {
				b := byte(base + i*step)
				unsigned += int(b)
				if b >= 128 {
					highCount++
				}
			}
		}
		results = append(results, fmt.Sprintf("%d %d", unsigned, unsigned-256*highCount))
		want := strings.Join(results, " | ")
		fmt.Fprintln(&input, row)
		fmt.Fprintf(&profiles, "%s\t%s\n", row, want)
		rows = append(rows, want)
	}
	for _, length := range []int{25, 47, 49, 97, 121, 505, 512} {
		for _, selected := range []int{0, length/24 - 1} {
			for _, base := range []int{0, 32, 127, 128, 255} {
				for _, offset := range []int{0, 11, 12, 23, 24, 511} {
					add(length, 512, selected, offset, base, 0, 255)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 24))
		for range 16800 {
			entries := random.IntN(21) + 1
			length := entries*24 + random.IntN(min(23, 512-entries*24)) + 1
			capacity := length + random.IntN(513-length)
			add(length, capacity, random.IntN(entries), random.IntN(512),
				random.IntN(256), random.IntN(256), random.IntN(256))
		}
	}

	dir, err := os.MkdirTemp("", "golean-tar-sparse-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(profiles.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TAR_SPARSE_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TAR_SPARSE_INPUT")
	if err := check.TestInPackage("archive/tar", "TestGoLeanSparseFields", "difftest/archive/tar/sparse-fields/testdata/sparse_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-tar-sparse-fields", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d tar sparse field and checksum profiles matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
