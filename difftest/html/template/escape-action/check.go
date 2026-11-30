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
	dir, err := os.MkdirTemp("", "golean-escape-action-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	input, output := filepath.Join(dir, "input"), filepath.Join(dir, "output")
	var rows []string
	for state := range 30 {
		for delim := range 4 {
			for part := range 4 {
				for mode := range 4 {
					rows = append(rows, fmt.Sprintf("%d %d %d %d", state, delim, part, mode))
				}
			}
		}
	}
	rows = append(rows, "7 3 0 2", "8 1 3 0", "10 0 0 0", "1 0 0 1")
	want := []string{"predefined", "ambiguous", "10 0 1|_html_template_jsvalescaper", "1 0 0|-"}
	wire := strings.Join(rows, "\n") + "\n"
	if err := os.WriteFile(input, []byte(wire), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_ACTION_INPUT", input); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_ACTION_OUTPUT", output); err != nil {
		return err
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscapeAction",
		"difftest/html/template/escape-action/testdata/action_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-html-template-escape-action", len(rows), bytes.NewBufferString(wire)) {
		if got != goRows[i] {
			return fmt.Errorf("input %s: Lean %q, Go %q", rows[i], got, goRows[i])
		}
	}
	fmt.Printf("%d escapeAction cases passed\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
