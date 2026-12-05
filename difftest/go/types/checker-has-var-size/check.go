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
	temp, err := os.MkdirTemp("", "golean-go-types-checker-has-var-size-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_CHECKER_HAS_VAR_SIZE_OUTPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_CHECKER_HAS_VAR_SIZE_OUTPUT")
	if err := check.TestInPackage("go/types", "TestGoLeanCheckerHasVarSize",
		"difftest/go/types/checker-has-var-size/testdata/checker_has_var_size_test.go"); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var input strings.Builder
	var outputs []string
	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		row, output, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("invalid Go row %q", line)
		}
		fmt.Fprintln(&input, row)
		outputs = append(outputs, output)
	}
	if len(outputs) != 2880 {
		return fmt.Errorf("got %d profiles, want 2880", len(outputs))
	}
	for i, got := range check.LeanRows("godiff-go-types-checker-has-var-size", len(outputs), strings.NewReader(input.String())) {
		if got != outputs[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, outputs[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d go/types.Checker.hasVarSize profiles.\n", len(outputs))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
