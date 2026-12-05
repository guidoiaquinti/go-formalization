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
	{"plain map index", "1 1 1 2 1 1 0 0 6 0 1 1 6 0 1", "0:6:0:s1,1:6:0:t1/2@0"},
	{"named types and nested positions", "1 1 4 5 3 1 3 2 4 3 5 0 9 0 4 1 9 0 4 2 9 0 4 3 9 0 4", "0:9:0:s4,1:9:0:t4/5@3,2:9:0:t4/5@4,3:9:0:t4/5@5"},
	{"invalid first assertion result", "1 0 3 2 2 1 8 2 9 0 9 0 3 1 9 0 3 2 9 0 3", "0:9:0:s3,1:9:0:s3,2:9:0:s3"},
	{"disabled type map", "0 1 4 5 3 1 3 2 4 3 5", "-"},
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-checker-record-comma-ok-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "go-rows")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_RECORD_COMMA_OK", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TYPES_CHECKER_RECORD_COMMA_OK")
	const fixture = "difftest/go/types/checker-record-comma-ok/testdata/checker_record_comma_ok_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerRecordCommaOk", fixture); err != nil {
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
	for i, got := range check.LeanRows("godiff-go-types-checker-record-comma-ok", len(witnesses), strings.NewReader(input.String())) {
		if x := witnesses[i]; got != x.want {
			return fmt.Errorf("%s: Lean %q, want %q", x.name, got, x.want)
		}
	}
	fmt.Printf("Go and Lean passed %d independent comma-ok recording witnesses.\n", len(witnesses))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
