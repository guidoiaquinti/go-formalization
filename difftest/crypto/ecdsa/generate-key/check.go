package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func readProfiles() (string, error) {
	dir, err := os.MkdirTemp("", "golean-ecdsa-generate-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.Setenv("GOLEAN_ECDSA_GENERATE_OUTPUT", path); err != nil {
		return "", err
	}
	defer os.Unsetenv("GOLEAN_ECDSA_GENERATE_OUTPUT")
	const fixture = "difftest/crypto/ecdsa/generate-key/testdata/generate_test.go"
	if err := check.TestInPackage("crypto/ecdsa", "TestGoLeanECDSAGenerateKey", fixture); err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	return string(data), err
}

func main() {
	input, err := readProfiles()
	if err != nil {
		log.Fatal(err)
	}
	profiles := strings.Fields(input)
	if len(profiles) != 50400 {
		log.Fatalf("read %d generated-key profiles, want 50400", len(profiles))
	}
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-generate-key", len(profiles), strings.NewReader(input)) {
		if got != profiles[i] {
			log.Fatalf("profile %d: Lean route=%s, want %s", i, got, profiles[i])
		}
	}
	fmt.Printf("%d ECDSA generated-key routing cases matched in Go and Lean\n", len(profiles))
}
