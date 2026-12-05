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
	dir, err := os.MkdirTemp("", "golean-reflect-pkg-path-for-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "rows")
	if err := os.Setenv("GOLEAN_REFLECT_PKG_PATH_FOR", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_REFLECT_PKG_PATH_FOR")
	const fixture = "difftest/reflect/pkg-path-for/testdata/"
	if err := check.TestInPackage("reflect", "TestGoLeanPkgPathFor",
		fixture+"pkg_path_for_test.go", fixture+"bridge_for_test.go", "difftest/reflect/type-pkg-path/testdata/bridge_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-reflect-pkg-path-for", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.pkgPathFor profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
