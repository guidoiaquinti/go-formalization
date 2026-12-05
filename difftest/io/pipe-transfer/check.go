package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func compare() error {
	dir, err := os.MkdirTemp("", "golean-pipe-transfer-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := os.Setenv("GOLEAN_PIPE_TRANSFER_OUTPUT", dir); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_PIPE_TRANSFER_OUTPUT")
	const fixture = "difftest/io/pipe-transfer/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanPipeTransfers", fixture+"export_test.go", fixture+"probe_test.go"); err != nil {
		return err
	}
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		return err
	}
	expected, err := os.ReadFile(filepath.Join(dir, "expected"))
	if err != nil {
		return err
	}
	rows := strings.Split(string(expected), "\n")
	if len(rows) != 89+74 {
		return fmt.Errorf("expected 163 transfer profiles, got %d", len(rows))
	}
	for i, got := range check.LeanRows("godiff-io-pipe-transfer", len(rows), strings.NewReader(string(input))) {
		if want := rows[i] + " | " + rows[i]; got != want {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Println("89 read calls and 74 write calls matched for both public and private pipe methods")
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
