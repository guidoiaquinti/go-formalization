package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	source string
	input  string
	want   string
}

var witnesses = []fixture{
	{"A[:3]", "0 0 3 2 -1 0 0 0 3 5 -1 0 0", "[]int"},
	{"A[:4]", "0 0 3 2 -1 0 0 0 4 5 -1 0 0", "[]int:bounds@5"},
	{"S[0:2:1]", "0 2 -1 2 0 0 4 0 2 6 0 1 8", "named-slice:order@8"},
	{"F()[:]", "0 4 3 2 -1 0 0 -1 0 0 -1 0 0", "invalid:nonsliceable@2"},
	{"\"abc\"[0:1:2]", "0 3 3 2 0 0 8 0 1 10 0 2 12", "invalid:slice@12"},
	{"index(2, 3)", "1 0 0 3 2 2", "int:2"},
	{"index(3, 3)", "1 0 0 3 3 2", "invalid type:-1:bounds@2"},
	{"index(-1, 0)", "1 0 0 0 -1 2", "invalid type:-1:negative@2"},
	{"index(2.0, 3)", "1 2 0 3 2 2", "int:2"},
	{"index(I, 3)", "1 1 0 3 0 2", "int:-1"},
	{"index(false, 3)", "1 4 0 3 0 2", "invalid type:-1:conversion@2"},
	{"[]int{1: 1, 1: true}", "2 -1 0 0 1 8 0 11 0 1 14 1 17", "2:duplicate@14:assignment@17"},
	{"[2]int{I: 1, 1}", "2 2 0 1 0 9 0 12 -1 0 15 0 15", "2:variable@9"},
	{"[2]int{2: 1}", "2 2 0 0 2 9 0 12", "1:bounds@9"},
	{"[]int{1, 1, 1}", "2 -1 0 -1 0 8 0 8 -1 0 11 0 11 -1 0 14 0 14", "3"},
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-checker-slices-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "go-rows")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_SLICES", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TYPES_CHECKER_SLICES")
	const test = "difftest/go/types/checker-slices/testdata/checker_slices_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerSlices", test); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	expected := make(map[string]fixture)
	for _, f := range witnesses {
		expected[f.input] = f
	}
	for line := range strings.SplitSeq(strings.TrimSuffix(string(data), "\n"), "\n") {
		row, outcome, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("malformed fixture row %q", line)
		}
		if f, found := expected[row]; found {
			if outcome != f.want {
				return fmt.Errorf("%s: Go %q, want %q", f.source, outcome, f.want)
			}
			delete(expected, row)
		}
	}
	for _, f := range expected {
		return fmt.Errorf("%s: no matching native witness row %s", f.source, f.input)
	}

	var input strings.Builder
	for _, f := range witnesses {
		fmt.Fprintln(&input, f.input)
	}
	for i, got := range check.LeanRows("godiff-go-types-checker-slices", len(witnesses), strings.NewReader(input.String())) {
		if f := witnesses[i]; got != f.want {
			return fmt.Errorf("%s: Lean %q, want %q", f.source, got, f.want)
		}
	}
	fmt.Printf("Go and Lean passed %d independent slice, index and indexed-element witnesses.\n", len(witnesses))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
