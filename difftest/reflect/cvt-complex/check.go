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
	dir, err := os.MkdirTemp("", "golean-reflect-cvt-complex-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "rows")
	if err := os.Setenv("GOLEAN_REFLECT_CVT_COMPLEX", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_REFLECT_CVT_COMPLEX")
	const fixture = "difftest/reflect/cvt-complex/testdata/"
	if err := check.TestInPackage("reflect", "TestGoLeanCvtComplex",
		fixture+"bridge_test.go", fixture+"cvt_complex_test.go"); err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var input strings.Builder
	var rows []string
	for line := range strings.SplitSeq(strings.TrimSpace(string(raw)), "\n") {
		row, want, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("invalid Go row %q", line)
		}
		fmt.Fprintln(&input, row)
		rows = append(rows, want)
	}
	if len(rows) != 63288 {
		return fmt.Errorf("got %d profiles, want 63288", len(rows))
	}
	for i, got := range check.LeanRows("godiff-reflect-cvt-complex", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.cvtComplex profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
