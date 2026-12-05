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
	temp, err := os.MkdirTemp("", "golean-go-types-checker-cycle-error-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_CHECKER_CYCLE_ERROR_OUTPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_CHECKER_CYCLE_ERROR_OUTPUT")
	if err := check.TestInPackage("go/types", "TestGoLeanCheckerCycleError",
		"difftest/go/types/checker-cycle-error/testdata/checker_cycle_error_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-go-types-checker-cycle-error", len(outputs), strings.NewReader(input.String())) {
		if got != outputs[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, outputs[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d go/types.Checker.cycleError profiles.\n", len(outputs))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
