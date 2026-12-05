package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var fields = [...]struct{ start, width int }{{0, 512}, {257, 6}, {263, 2}, {265, 32}, {297, 32}, {329, 8}, {337, 8}, {345, 131}, {476, 12}, {488, 12}, {508, 4}}

func run() error {
	var input, profiles strings.Builder
	var rows []string
	for offset := range 512 {
		for seed := range 256 {
			step := (offset + 2*seed) % 256
			var results []string
			for _, f := range fields {
				before := byte(seed + (f.start+offset%f.width)*step)
				results = append(results, fmt.Sprintf("%d %d %d %d %d", f.start, f.width,
					512-f.start, before, ^before))
			}
			row := fmt.Sprintf("%d %d %d", offset, seed, step)
			want := strings.Join(results, " | ")
			fmt.Fprintln(&input, row)
			fmt.Fprintf(&profiles, "%s\t%s\n", row, want)
			rows = append(rows, want)
		}
	}

	dir, err := os.MkdirTemp("", "golean-tar-star-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(profiles.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TAR_STAR_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TAR_STAR_INPUT")
	if err := check.TestInPackage("archive/tar", "TestGoLeanHeaderSTAR", "difftest/archive/tar/header-star/testdata/star_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-tar-header-star", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d tar STAR field profiles matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
