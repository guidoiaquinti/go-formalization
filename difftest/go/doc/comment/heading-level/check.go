package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func compare() error {
	levels := []int{math.MinInt, math.MinInt + 1, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, math.MaxInt - 1, math.MaxInt}
	seeds := []uint64{17, 103, 2027}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			levels = append(levels, int(random.Uint64()))
		}
	}

	var input strings.Builder
	for _, level := range levels {
		fmt.Fprintln(&input, level)
	}
	dir, err := os.MkdirTemp("", "golean-doc-comment-heading-level-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "levels")
	if err := os.WriteFile(path, []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DOC_COMMENT_HEADING_LEVELS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_COMMENT_HEADING_LEVELS")
	const fixture = "difftest/go/doc/comment/heading-level/testdata/heading_level_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanPrinterHeadingLevel", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-heading-level", len(levels), strings.NewReader(input.String())) {
		level := levels[i]
		want := 3
		if level > 0 {
			want = level
		}
		if got != strconv.Itoa(want) {
			return fmt.Errorf("heading level %d: Lean returned %q, want %d", level, got, want)
		}
	}
	fmt.Printf("Printer.headingLevel: %s (%s/%s) and Lean agree on %d signed %d-bit inputs (PCG seeds %v, stream 0)\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, len(levels), strconv.IntSize, seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
