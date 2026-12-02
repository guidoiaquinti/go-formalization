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
	dir, err := os.MkdirTemp("", "golean-new-private-key-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := os.Setenv("GOLEAN_FIPS_NEW_PRIVATE_KEY", dir); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/ecdh", "TestGoLeanFipsNewPrivateKey", "difftest/crypto/internal/fips140/ecdh/new-private-key/testdata/new_private_key_test.go"); err != nil {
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
	if len(want) != 51028 {
		return fmt.Errorf("Go produced %d profiles, want 51028", len(want))
	}
	for i, got := range check.LeanRows("godiff-fips-ecdh-new-private-key", len(want), bytes.NewReader(input)) {
		if got != want[i] {
			return fmt.Errorf("profile %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean FIPS NIST private key profiles matched\n", len(want))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
