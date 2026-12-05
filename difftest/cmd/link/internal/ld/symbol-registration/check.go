package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func goCases() ([]byte, error) {
	temp, err := os.MkdirTemp("", "golean-linker-symbol-registration-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.Setenv("GOLEAN_LINKER_SYMBOL_REGISTRATION", data); err != nil {
		return nil, err
	}
	defer os.Unsetenv("GOLEAN_LINKER_SYMBOL_REGISTRATION")
	const fixture = "difftest/cmd/link/internal/ld/symbol-registration/testdata/symbol_registration_test.go"
	if err := check.TestInPackage("cmd/link/internal/ld", "TestGoLeanLinkerSymbolRegistration", fixture); err != nil {
		return nil, err
	}
	return os.ReadFile(data)
}

func run() error {
	raw, err := goCases()
	if err != nil {
		return err
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	inputs := make([]string, len(rows))
	wants := make([]string, len(rows))
	for i, row := range rows {
		input, want, ok := strings.Cut(row, "\t")
		if !ok {
			return fmt.Errorf("invalid Go oracle output %q", row)
		}
		inputs[i], wants[i] = input, want
	}
	for i, got := range check.LeanRows("godiff-linker-symbol-registration", len(rows), strings.NewReader(strings.Join(inputs, "\n")+"\n")) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", inputs[i], got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive bounded linker symbol registration traces agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
