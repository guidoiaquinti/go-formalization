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
	dir, err := os.MkdirTemp("", "golean-js-tmpl-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	input, output := filepath.Join(dir, "input"), filepath.Join(dir, "output")
	var rows []string
	add := func(mode int, data []byte) {
		var line strings.Builder
		fmt.Fprint(&line, mode)
		for _, b := range data {
			fmt.Fprint(&line, " ", b)
		}
		rows = append(rows, line.String())
	}
	for mode := range 2 {
		var visit func([]byte)
		visit = func(data []byte) {
			add(mode, data)
			if len(data) < 4 {
				for _, b := range []byte{36, 92, 96, 123, 125, 255} {
					visit(append(data, b))
				}
			}
		}
		visit(nil)
	}
	add(0, []byte{96, 255})
	add(1, []byte{36, 123, 255})
	add(1, []byte{92, 96, 92})
	want := []string{"1 1 0", "2 2 2", "3 3 0"}
	wire := strings.Join(rows, "\n") + "\n"
	if err := os.WriteFile(input, []byte(wire), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JS_TMPL_INPUT", input); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JS_TMPL_OUTPUT", output); err != nil {
		return err
	}
	if err := check.TestInPackage("html/template", "TestGoLeanJSTmpl",
		"difftest/html/template/js-tmpl/testdata/literal_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-html-template-js-tmpl", len(rows), bytes.NewBufferString(wire)) {
		if got != goRows[i] {
			return fmt.Errorf("input %s: Lean %q, Go %q", rows[i], got, goRows[i])
		}
	}
	fmt.Printf("%d tJSTmpl cases passed\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
