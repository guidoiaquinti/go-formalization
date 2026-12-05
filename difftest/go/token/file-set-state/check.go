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
	temp, err := os.MkdirTemp("", "golean-file-set-state-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	data := filepath.Join(temp, "cases")
	if err := os.Setenv("GOLEAN_FILE_SET_STATE", data); err != nil {
		return err
	}
	const fixture = "difftest/go/token/file-set-state/testdata/state_test.go"
	if err := check.TestInPackage("go/token", "TestGoLeanFileSetState", fixture); err != nil {
		return err
	}
	raw, err := os.ReadFile(data)
	if err != nil {
		return err
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	inputs := make([]string, len(rows))
	wants := make([]string, len(rows))
	for i, row := range rows {
		input, want, ok := strings.Cut(row, "|")
		if !ok {
			return fmt.Errorf("invalid Go oracle output %q", row)
		}
		inputs[i], wants[i] = input, want
	}
	for i, got := range check.LeanRows("godiff-go-token-file-set-state", len(rows), strings.NewReader(strings.Join(inputs, "\n")+"\n")) {
		if got != wants[i] {
			return fmt.Errorf("case [%s]: Lean returned %q, want %q", inputs[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic file set state profiles agreed in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
