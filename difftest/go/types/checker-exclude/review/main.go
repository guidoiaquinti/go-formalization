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
	{"empty mask preserves no-value mode", "0 0 0 1 2", "1"},
	{"type-only mask preserves no-value mode", "0 0 1 1 2", "1"},
	{"no-value without type exclusion", "1 0 0 1 2", "0:value-or-type@2"},
	{"no-value with type exclusion", "1 0 1 1 2", "0:value@2"},
	{"excluded builtin", "0 1 0 2 7", "0:builtin@7"},
	{"unexcluded builtin", "1 0 1 2 0", "2"},
	{"excluded type", "0 0 1 3 2", "0:type@2"},
	{"unexcluded type", "1 1 0 3 7", "3"},
	{"constant under all exclusions", "1 1 1 4 2", "4"},
	{"variable under all exclusions", "1 1 1 5 2", "5"},
	{"map-index under all exclusions", "1 1 1 6 2", "6"},
	{"value under all exclusions", "1 1 1 7 2", "7"},
	{"comma-ok under all exclusions", "1 1 1 8 2", "8"},
	{"invalid under all exclusions", "1 1 1 0 2", "0"},
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-checker-exclude-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "go-rows")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_EXCLUDE", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TYPES_CHECKER_EXCLUDE")
	const fixture = "difftest/go/types/checker-exclude/testdata/checker_exclude_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerExclude", fixture); err != nil {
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
	for i, got := range check.LeanRows("godiff-go-types-checker-exclude", len(witnesses), strings.NewReader(input.String())) {
		if x := witnesses[i]; got != x.want {
			return fmt.Errorf("%s: Lean %q, want %q", x.name, got, x.want)
		}
	}
	fmt.Printf("Go and Lean passed %d independent exclusion witnesses.\n", len(witnesses))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
