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
	dir, err := os.MkdirTemp("", "golean-hash-to-int-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := os.Setenv("GOLEAN_ECDSA_HASH_TO_INT", dir); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/ecdsa", "TestGoLeanHashToInt",
		"difftest/crypto/ecdsa/hash-to-int/testdata/hash_test.go"); err != nil {
		return err
	}
	wire, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		return err
	}
	output, err := os.ReadFile(filepath.Join(dir, "output"))
	if err != nil {
		return err
	}
	want := strings.Split(strings.TrimSuffix(string(output), "\n"), "\n")
	if len(want) != 51080 {
		return fmt.Errorf("got %d profiles, want 51080", len(want))
	}
	for i, got := range check.LeanRows("godiff-ecdsa-hash-to-int", len(want), bytes.NewReader(wire)) {
		if got != want[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean ECDSA hash truncation profiles matched\n", len(want))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
