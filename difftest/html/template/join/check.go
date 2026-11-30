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
	dir, err := os.MkdirTemp("", "golean-join-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	inputPath, outputPath := filepath.Join(dir, "input"), filepath.Join(dir, "output")
	var contexts []string
	for _, state := range []int{0, 1, 2, 3, 4, 7, 8, 10, 27, 30} {
		for _, delim := range []int{0, 3} {
			for url := range 2 {
				for js := range 2 {
					contexts = append(contexts, fmt.Sprintf("%d %d %d %d", state, url, js, delim))
				}
			}
		}
	}
	var rows []string
	for _, left := range contexts {
		for _, right := range contexts {
			rows = append(rows, left+" "+right)
		}
	}
	wire := strings.Join(rows, "\n") + "\n"
	if err := os.WriteFile(inputPath, []byte(wire), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JOIN_INPUT", inputPath); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JOIN_OUTPUT", outputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("html/template", "TestGoLeanJoin",
		"difftest/html/template/join/testdata/join_test.go"); err != nil {
		return err
	}
	output, err := os.ReadFile(outputPath)
	if err != nil {
		return err
	}
	goRows := strings.Split(strings.TrimSuffix(string(output), "\n"), "\n")
	if len(goRows) != len(rows) {
		return fmt.Errorf("Go returned %d rows, want %d", len(goRows), len(rows))
	}
	anchors := map[string]string{
		"27 0 0 0 27 1 1 3": "27 0 0 0",
		"30 0 0 0 8 1 1 3":  "8 1 1 3",
		"8 0 0 3 8 1 0 3":   "8 3 0 3",
		"10 0 0 0 10 0 1 0": "10 0 2 0",
		"4 0 0 0 7 0 0 3":   "7 0 0 3",
		"0 0 0 0 10 0 0 0":  "branch",
	}
	for i, row := range rows {
		if expected, ok := anchors[row]; ok && goRows[i] != expected {
			return fmt.Errorf("contexts %s: Go %q, expected %q", row, goRows[i], expected)
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-join", len(rows), bytes.NewBufferString(wire)) {
		if got != goRows[i] {
			return fmt.Errorf("contexts %s: Lean %q, Go %q", rows[i], got, goRows[i])
		}
	}
	fmt.Printf("%d join context pairs passed\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
