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
	dir, err := os.MkdirTemp("", "golean-t-js-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	input, output := filepath.Join(dir, "input"), filepath.Join(dir, "output")
	var rows []string
	add := func(prior, stack int, data []byte) {
		var line strings.Builder
		fmt.Fprint(&line, prior, " ", stack)
		for _, b := range data {
			fmt.Fprint(&line, " ", b)
		}
		rows = append(rows, line.String())
	}
	for prior := range 3 {
		for stack := -1; stack <= 1; stack++ {
			var visit func([]byte)
			visit = func(data []byte) {
				add(prior, stack, data)
				if len(data) < 3 {
					for _, b := range []byte{34, 39, 42, 47, 60, 45, 96, 123, 125, 35, 33, 62, 120} {
						visit(append(data, b))
					}
				}
			}
			visit(nil)
		}
	}
	add(2, -1, []byte("/x"))
	add(1, -1, []byte("<!--"))
	add(1, 0, []byte("}"))
	want := []string{"27 0 -1 2", "17 1 -1 4", "13 1 -1 1"}
	wire := strings.Join(rows, "\n") + "\n"
	if err := os.WriteFile(input, []byte(wire), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TJS_INPUT", input); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TJS_OUTPUT", output); err != nil {
		return err
	}
	if err := check.TestInPackage("html/template", "TestGoLeanTJS",
		"difftest/html/template/t-js/testdata/js_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-html-template-t-js", len(rows), bytes.NewBufferString(wire)) {
		if got != goRows[i] {
			return fmt.Errorf("input %s: Lean %q, Go %q", rows[i], got, goRows[i])
		}
	}
	fmt.Printf("%d tJS cases passed\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
