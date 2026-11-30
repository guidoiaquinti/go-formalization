package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	dir, err := os.MkdirTemp("", "golean-t-css-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	input, output := filepath.Join(dir, "input"), filepath.Join(dir, "output")
	var rows []string
	add := func(data []byte) {
		var line strings.Builder
		fmt.Fprint(&line, 0)
		for _, b := range data {
			fmt.Fprint(&line, " ", b)
		}
		rows = append(rows, line.String())
	}
	var visit func([]byte)
	visit = func(data []byte) {
		add(data)
		if len(data) < 4 {
			for _, b := range []byte{32, 34, 39, 40, 42, 47, 117, 255} {
				visit(append(data, b))
			}
		}
	}
	visit(nil)
	for _, value := range []string{"URL(", "url ( \t\"x", "url('x", "url( x", "myurl(", "//", "/*", "\""} {
		add([]byte(value))
	}
	want := []string{"24 4", "22 8", "23 5", "24 5", "19 6", "26 2", "25 2", "20 1"}
	wire := strings.Join(rows, "\n") + "\n"
	if err := os.WriteFile(input, []byte(wire), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TCSS_INPUT", input); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TCSS_OUTPUT", output); err != nil {
		return err
	}
	if err := check.TestInPackage("html/template", "TestGoLeanTCSS",
		"difftest/html/template/t-css/testdata/css_test.go"); err != nil {
		return err
	}
	result, err := os.ReadFile(output)
	if err != nil {
		return err
	}
	goRows := strings.Split(strings.TrimSuffix(string(result), "\n"), "\n")
	if len(goRows) != len(rows) {
		return fmt.Errorf("Go returned %d rows, want %d", len(goRows), len(rows))
	}
	for i, expected := range want {
		if got := goRows[len(rows)-len(want)+i]; got != expected {
			return fmt.Errorf("anchor %d: Go %q, want %q", i, got, expected)
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-t-css", len(rows), bytes.NewBufferString(wire)) {
		if got != goRows[i] {
			return fmt.Errorf("input %s: Lean %q, Go %q", rows[i], got, goRows[i])
		}
	}
	fmt.Printf("%d tCSS cases passed\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
