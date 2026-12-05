package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var witnesses = []struct{ name, wire, want string }{
	{"zero-result call", "1 0 0", "1"},
	{"single-result call", "7 0 0", "7"},
	{"two-result call", "7 2 0", "0:multiple@0"},
	{"two-result call at a nonzero offset", "7 2 7", "0:multiple@7"},
	{"three-result call", "7 3 2", "0:multiple@2"},
	{"twelve-result call", "7 12 7", "0:multiple@7"},
	{"builtin", "2 0 2", "2"},
	{"type expression", "3 0 2", "3"},
	{"constant", "4 0 2", "4"},
	{"addressable variable", "5 0 2", "5"},
	{"map-index", "6 0 2", "6"},
	{"comma-ok expression", "9 0 2", "9"},
	{"prior undefined-name operand", "0 0 2", "0"},
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-checker-single-value-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "go-rows")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_SINGLE_VALUE", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TYPES_CHECKER_SINGLE_VALUE")
	const fixture = "difftest/go/types/checker-single-value/testdata/checker_single_value_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerSingleValue", fixture); err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	seen := make(map[string]bool)
	for line := range strings.SplitSeq(strings.TrimSpace(string(raw)), "\n") {
		row, result, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("malformed fixture row")
		}
		for _, x := range witnesses {
			if row == x.wire {
				if result != x.want {
					return fmt.Errorf("%s: Go %q, want %q", x.name, result, x.want)
				}
				seen[row] = true
			}
		}
	}
	var input strings.Builder
	for _, x := range witnesses {
		if !seen[x.wire] {
			return fmt.Errorf("missing Go witness %s (%s)", x.name, x.wire)
		}
		fmt.Fprintln(&input, x.wire)
	}
	for i, got := range check.LeanRows("godiff-go-types-checker-single-value", len(witnesses), strings.NewReader(input.String())) {
		if x := witnesses[i]; got != x.want {
			return fmt.Errorf("%s: Lean %q, want %q", x.name, got, x.want)
		}
	}
	fmt.Printf("Go and Lean passed %d independent single-value witnesses.\n", len(witnesses))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
