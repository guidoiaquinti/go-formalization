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
	temp, err := os.MkdirTemp("", "golean-go-types-named-lookup-method-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "rows")
	if err := os.Setenv("GOLEAN_NAMED_LOOKUP_METHOD_OUTPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_NAMED_LOOKUP_METHOD_OUTPUT")
	if err := check.TestInPackage("go/types", "TestGoLeanNamedLookupMethod",
		"difftest/go/types/named-lookup-method/testdata/named_lookup_method_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-go-types-named-lookup-method", len(outputs), strings.NewReader(input.String())) {
		if got != outputs[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, outputs[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d go/types.Named.lookupMethod profiles.\n", len(outputs))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
