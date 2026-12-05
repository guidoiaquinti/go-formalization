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
	{"empty nil set", "0", "false:"},
	{"empty allocated set", "1", "true:"},
	{"first fields", "0 1 -1 1 20 100 3 -1 2 27 111", "true:true:1:;true:true:1,2:;true:1,2"},
	{"exported redeclarations keep first", "0 1 -1 1 20 100 1 -1 2 27 111 1 -1 3 34 122",
		"true:true:1:;false:true:1:M@111,F@20;false:true:1:M@122,F@20;true:1"},
	{"same-path local duplicate without previous position", "1 2 0 1 -1 100 2 0 2 27 111",
		"true:true:1:;false:true:1:M@111;true:1"},
	{"local package identity", "0 2 0 1 20 100 2 1 2 27 111 2 0 3 34 122",
		"true:true:1:;true:true:1,2:;false:true:1,2:M@122,F@20;true:1,2"},
	{"missing incoming position still uses call site", "1 1 -1 1 20 100 1 -1 2 -1 111",
		"true:true:1:;false:true:1:M@111,F@20;true:1"},
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-declare-set-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "go-rows")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_DECLARE_SET", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TYPES_CHECKER_DECLARE_SET")
	const fixture = "difftest/go/types/checker-declare-set/testdata/checker_declare_set_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerDeclareSet", fixture); err != nil {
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
	for i, got := range check.LeanRows("godiff-go-types-checker-declare-set", len(witnesses), strings.NewReader(input.String())) {
		if x := witnesses[i]; got != x.want {
			return fmt.Errorf("%s: Lean %q, want %q", x.name, got, x.want)
		}
	}
	fmt.Printf("Go and Lean passed %d independent declaration set witnesses.\n", len(witnesses))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
