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
	{"return", "3", "true"},
	{"resolved panic", "2 1", "true"},
	{"ordinary or shadowing call", "2 0", "false"},
	{"unconditional loop", "10 0 8 0", "true"},
	{"conditioned loop", "10 1 8 0", "false"},
	{"direct break", "10 0 8 1 6 -1", "false"},
	{"nested unlabelled break", "10 0 8 1 10 0 8 1 6 -1", "true"},
	{"nested break to outer label", "7 1 10 0 8 1 10 0 8 1 6 1", "false"},
	{"range with return", "11 8 1 3", "false"},
	{"if without else", "9 0 8 1 3", "false"},
	{"both if branches", "9 1 8 1 3 8 1 3", "true"},
	{"switch without default", "12 1 0 8 1 3", "false"},
	{"switch with default", "12 1 1 8 1 3", "true"},
	{"empty select", "13 0", "true"},
	{"select default with break", "13 1 8 1 6 -1", "false"},
	{"return with trailing empty statements", "8 3 3 1 1", "true"},
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-checker-termination-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "go-rows")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_TERMINATION", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TYPES_CHECKER_TERMINATION")
	const fixture = "difftest/go/types/checker-termination/testdata/checker_termination_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerTermination", fixture); err != nil {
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
	for i, got := range check.LeanRows("godiff-go-types-checker-termination", len(witnesses), strings.NewReader(input.String())) {
		if x := witnesses[i]; got != x.want {
			return fmt.Errorf("%s: Lean %q, want %q", x.name, got, x.want)
		}
	}
	fmt.Printf("Go and Lean passed %d independent termination witnesses.\n", len(witnesses))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
