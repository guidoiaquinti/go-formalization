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
	dir, err := os.MkdirTemp("", "golean-cbc-decrypter-crypt-blocks-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := os.Setenv("GOLEAN_CBC_DECRYPT", dir); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanCBCDecrypt",
		"difftest/crypto/cipher/cbc-decrypter-crypt-blocks/testdata/decrypt_test.go"); err != nil {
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
	if len(want) != 51016 {
		return fmt.Errorf("got %d profiles, want 51016", len(want))
	}
	for i, got := range check.LeanRows("godiff-cipher-cbc-decrypt-blocks", len(want), bytes.NewReader(wire)) {
		if got != want[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean CBC decryption profiles matched\n", len(want))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
