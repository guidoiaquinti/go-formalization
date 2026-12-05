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
	temp, err := os.MkdirTemp("", "golean-runtime-source-function-name-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "cases")
	if err := os.Setenv("GOLEAN_RUNTIME_SOURCE_FUNCTION_NAME", path); err != nil {
		return nil, err
	}
	if err := check.TestInPackage("runtime", "TestGoLeanSourceFunctionName", "difftest/runtime/source-function-name/testdata/source_function_name_test.go", "difftest/runtime/source-function-name/testdata/capture_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-runtime-source-function-name", len(rows), strings.NewReader(strings.Join(inputs, "\n")+"\n")) {
		if got != wants[i] {
			log.Fatalf("entry [%s]: Lean returned %q, want %q", inputs[i], got, wants[i])
		}
	}
	fmt.Printf("%d runtime srcFunc.name profiles agreed in Go and Lean\n", len(rows))
}
