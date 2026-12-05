package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-profile-rates-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PROFILE_RATE_OUTPUT", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PROFILE_RATE_OUTPUT")
	const dir = "difftest/runtime/profile-rates/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanProfileRates", dir+"export_test.go", dir+"profile_rates_test.go"); err != nil {
		return err
	}
	data, err := os.ReadFile(file.Name())
	if err != nil {
		return err
	}
	var input strings.Builder
	var wants []string
	for line := range strings.SplitSeq(strings.TrimSuffix(string(data), "\n"), "\n") {
		row, want, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("malformed owned profile fixture %q", line)
		}
		fmt.Fprintln(&input, row)
		wants = append(wants, want)
	}
	for i, got := range check.LeanRows("godiff-runtime-profile-rates", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("row %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d bounded profiling rows.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
