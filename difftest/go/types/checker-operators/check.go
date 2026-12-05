package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func cases() ([]byte, error) {
	temp, err := os.MkdirTemp("", "golean-go-types-checker-operators-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "cases")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_OPERATORS", path); err != nil {
		return nil, err
	}
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerOperators", "difftest/go/types/checker-operators/testdata/checker_operators_test.go"); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func main() {
	raw, err := cases()
	if err != nil {
		log.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	inputs, wants := make([]string, len(rows)), make([]string, len(rows))
	for i, row := range rows {
		input, want, ok := strings.Cut(row, "|")
		if !ok {
			log.Fatalf("invalid Go row %q", row)
		}
		inputs[i], wants[i] = input, want
	}
	for i, got := range check.LeanRows("godiff-go-types-checker-operators", len(rows), strings.NewReader(strings.Join(inputs, "\n")+"\n")) {
		if got != wants[i] {
			log.Fatalf("ABI [%s]: Lean returned %q, want %q", inputs[i], got, wants[i])
		}
	}
	fmt.Printf("%d go types checker operator profiles agreed in Go and Lean\n", len(rows))
}
