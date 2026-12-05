package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-env-reparse-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_ENV_REPARSE_FIXTURE", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_ENV_REPARSE_FIXTURE")
	const dir = "difftest/runtime/env-reparse/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanEnvReparse", dir+"export_test.go", dir+"env_reparse_test.go"); err != nil {
		return err
	}
	data, err := os.ReadFile(file.Name())
	if err != nil {
		return err
	}
	var input strings.Builder
	var wants []string
	for line := range strings.SplitSeq(strings.TrimSuffix(string(data), "\n"), "\n") {
		row, want, ok := strings.Cut(line, "\t")
		if !ok {
			return fmt.Errorf("malformed owned fixture %q", line)
		}
		fmt.Fprintln(&input, row)
		wants = append(wants, want)
	}
	for i, got := range check.LeanRows("godiff-runtime-env-reparse", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d synthetic environment and telemetry reparse rows.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
