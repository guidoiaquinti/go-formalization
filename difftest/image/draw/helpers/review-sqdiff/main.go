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
	dir, err := os.MkdirTemp("", "golean-review-draw-sqdiff-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "rows")
	if err := os.Setenv("GOLEAN_REVIEW_DRAW_SQDIFF", path); err != nil {
		return err
	}
	const fixture = "difftest/image/draw/helpers/review-sqdiff/testdata/sqdiff_test.go"
	if err := check.TestInPackage("image/draw", "TestGoLeanReviewSqDiff", fixture); err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(rows) != 8 {
		return fmt.Errorf("got %d reviewer rows, want 8", len(rows))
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
	fmt.Println("Go and Lean passed eight image/draw sqDiff reviewer controls")
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
