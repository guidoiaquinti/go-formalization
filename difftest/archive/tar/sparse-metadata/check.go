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

type entry struct{ offset, length int64 }

func run() error {
	var input, profiles strings.Builder
	var rows []string
	add := func(offset, size int64, probe entry, entries []entry) {
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d", offset, size, probe.offset, probe.length)
		valid := size >= 0
		for i, e := range entries {
			fmt.Fprintf(&row, " %d %d", e.offset, e.length)
			if e.offset < 0 || e.length < 0 || e.offset+e.length > size {
				valid = false
			}
			if i > 0 && e.offset < entries[i-1].offset+entries[i-1].length {
				valid = false
			}
		}
		padding := offset % 512
		if padding < 0 {
			padding += 512
		}
		if padding != 0 {
			padding = 512 - padding
		}
		want := fmt.Sprintf("%d %d %t", padding, probe.offset+probe.length, valid)
		fmt.Fprintln(&input, row.String())
		fmt.Fprintf(&profiles, "%s\t%s\n", row.String(), want)
		rows = append(rows, want)
	}
	for offset := int64(-512); offset <= 512; offset++ {
		for _, entries := range [][]entry{nil, {{0, 0}}, {{0, 1}}, {{1, 0}, {1, 1}}, {{0, 2}, {1, 0}}} {
			add(offset, 2, entry{offset: offset + 512, length: 5}, entries)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			var entries []entry
			var end int64
			for range random.IntN(9) {
				start := end + int64(random.IntN(17))
				length := int64(random.IntN(17))
				entries = append(entries, entry{start, length})
				end = start + length
			}
			size := end + int64(random.IntN(17))
			if i%6 == 1 && len(entries) > 0 {
				size = end - 1
			}
			if i%6 == 2 && len(entries) > 1 {
				entries[0], entries[1] = entries[1], entries[0]
			}
			if i%6 == 3 && len(entries) > 0 {
				entries[0].length = -1
			}
			if i%6 == 4 && len(entries) > 0 {
				entries[0].offset = -1
			}
			if i%6 == 5 {
				size = -1
			}
			add(int64(random.IntN(1<<21)-(1<<20)), size,
				entry{int64(random.IntN(1 << 20)), int64(random.IntN(1 << 20))}, entries)
		}
	}

	dir, err := os.MkdirTemp("", "golean-tar-metadata-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(profiles.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TAR_METADATA_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TAR_METADATA_INPUT")
	if err := check.TestInPackage("archive/tar", "TestGoLeanSparseMetadata", "difftest/archive/tar/sparse-metadata/testdata/metadata_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-tar-sparse-metadata", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d tar padding and sparse metadata profiles matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
