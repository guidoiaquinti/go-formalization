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
	dir, err := os.MkdirTemp("", "golean-js-delimited-")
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
	for mode := range 3 {
		var visit func([]byte)
		visit = func(data []byte) {
			add(mode, data)
			if len(data) < 4 {
				for _, b := range []byte{34, 39, 47, 60, 91, 92, 93, 255} {
					visit(append(data, b))
				}
			}
		}
		visit(nil)
	}
	add(2, []byte("<"))
	add(0, []byte{92})
	add(2, []byte{91, 47})
	add(2, []byte{91, 47, 93, 47, 255})
	add(2, []byte("</script"))
	add(2, []byte("</ScRiPt/"))
	want := []string{"0 1", "2 1", "3 2", "1 4", "0 8", "1 9"}
	wire := strings.Join(rows, "\n") + "\n"
	if err := os.WriteFile(input, []byte(wire), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JS_DELIMITED_INPUT", input); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JS_DELIMITED_OUTPUT", output); err != nil {
		return err
	}
	if err := check.TestInPackage("html/template", "TestGoLeanJSDelimited",
		"difftest/html/template/js-delimited/testdata/delimited_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-html-template-js-delimited", len(rows), bytes.NewBufferString(wire)) {
		if got != goRows[i] {
			return fmt.Errorf("input %s: Lean %q, Go %q", rows[i], got, goRows[i])
		}
	}
	fmt.Printf("%d tJSDelimited cases passed\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
