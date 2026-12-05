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
	temp, err := os.MkdirTemp("", "golean-go-types-operand-invalidate-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_OPERAND_INVALIDATE_OUTPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_OPERAND_INVALIDATE_OUTPUT")
	if err := check.TestInPackage("go/types", "TestGoLeanOperandInvalidate",
		"difftest/go/types/operand-invalidate/testdata/operand_invalidate_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-go-types-operand-invalidate", len(outputs), strings.NewReader(input.String())) {
		if got != outputs[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, outputs[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d go/types operand.invalidate profiles.\n", len(outputs))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
