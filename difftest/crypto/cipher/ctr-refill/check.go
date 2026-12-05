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
	dir, err := os.MkdirTemp("", "golean-ctr-refill-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := os.Setenv("GOLEAN_CTR_REFILL", dir); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanCTRRefill",
		"difftest/crypto/cipher/ctr-refill/testdata/refill_test.go"); err != nil {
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
	if len(want) != 51004 {
		return fmt.Errorf("got %d profiles, want 51004", len(want))
	}
	for i, got := range check.LeanRows("godiff-cipher-ctr-refill", len(want), bytes.NewReader(wire)) {
		if got != want[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean CTR refill profiles matched\n", len(want))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
