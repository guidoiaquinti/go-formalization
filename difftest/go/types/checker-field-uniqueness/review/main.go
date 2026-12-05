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
	{"foreign exported field", "1 1 1 1 0 133 1 1 1 20", "M@133,F@20"},
	{"unpositioned field", "1 1 1 1 0 133 1 1 0 -1", "M@133"},
	{"same package local field", "1 1 2 2 0 122 2 2 0 20", "M@122,F@20"},
	{"foreign local field", "1 1 2 2 0 122 2 2 1 20", ""},
	{"blank field", "1 1 1 1 0 133 0 0 0 20", ""},
	{"embedded field", "1 1 1 4 0 100 1 4 0 20", "M@100,F@20"},
	{"field order", "1 2 1 4 0 100 1 1 0 133 1 1 0 20 1 4 0 27", "M@133,F@20,M@100,F@27"},
	{"named nonstruct", "0 1 1 1 0 133", ""},
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-field-uniqueness-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "go-rows")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_FIELD_UNIQUENESS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TYPES_CHECKER_FIELD_UNIQUENESS")
	const fixture = "difftest/go/types/checker-field-uniqueness/testdata/checker_field_uniqueness_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerFieldUniqueness", fixture); err != nil {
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
			return fmt.Errorf("missing Go witness %s", x.name)
		}
		fmt.Fprintln(&input, x.wire)
	}
	for i, got := range check.LeanRows("godiff-go-types-checker-field-uniqueness", len(witnesses), strings.NewReader(input.String())) {
		if x := witnesses[i]; got != x.want {
			return fmt.Errorf("%s: Lean %q, want %q", x.name, got, x.want)
		}
	}
	fmt.Printf("Go and Lean passed %d independent field uniqueness witnesses.\n", len(witnesses))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
