package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	dir, err := os.MkdirTemp("", "golean-review-draw-geometry-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "rows")
	if err := os.Setenv("GOLEAN_REVIEW_DRAW_GEOMETRY", path); err != nil {
		return err
	}
	const fixture = "difftest/image/draw/helpers/review-geometry/testdata/geometry_test.go"
	if err := check.TestInPackage("image/draw", "TestGoLeanReviewDrawGeometry", fixture); err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(rows) != 13 {
		return fmt.Errorf("got %d reviewer rows, want 13", len(rows))
	}
	var input strings.Builder
	wants := make([]string, len(rows))
	for i, row := range rows {
		profile, want, ok := strings.Cut(row, "|")
		if !ok {
			return fmt.Errorf("invalid Go row %q", row)
		}
		fmt.Fprintln(&input, profile)
		wants[i] = want
	}
	for i, got := range check.LeanRows("godiff-image-draw-helpers", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %q: Lean got %q", rows[i], got)
		}
	}
	fmt.Println("Go and Lean passed 13 image/draw geometry reviewer controls")
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
