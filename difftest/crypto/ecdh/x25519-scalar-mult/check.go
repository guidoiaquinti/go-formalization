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
	dir, err := os.MkdirTemp("", "golean-x25519-scalar-mult-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := os.Setenv("GOLEAN_X25519_SCALAR_MULT", dir); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/ecdh", "TestGoLeanX25519ScalarMult", "difftest/crypto/ecdh/x25519-scalar-mult/testdata/scalar_mult_test.go"); err != nil {
		return err
	}
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		return err
	}
	output, err := os.ReadFile(filepath.Join(dir, "output"))
	if err != nil {
		return err
	}
	want := strings.Split(strings.TrimSuffix(string(output), "\n"), "\n")
	if len(want) != 51014 {
		return fmt.Errorf("Go produced %d profiles, want 51014", len(want))
	}
	for i, got := range check.LeanRows("godiff-ecdh-x25519-scalar-mult", len(want), bytes.NewReader(input)) {
		if got != want[i] {
			return fmt.Errorf("profile %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean X25519 scalar multiplication profiles matched\n", len(want))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
