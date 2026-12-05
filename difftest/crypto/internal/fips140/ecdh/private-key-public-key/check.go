package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/internal/fips140/ecdh", "TestGoLeanPrivateKeyPublicKey",
		"difftest/crypto/internal/fips140/ecdh/private-key-public-key/testdata/public_key_test.go"); err != nil {
		log.Fatal(err)
	}
	if err := check.TestInPackage("crypto/internal/fips140/ecdsa", "TestGoLeanPrivateKeyPublicKey",
		"difftest/crypto/internal/fips140/ecdh/private-key-public-key/testdata/ecdsa_public_key_test.go"); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0\n1 0\n1 1\n1 2\n")
	expected := []string{"panic", "embedded 0", "embedded 1", "embedded 2"}
	for i, got := range check.LeanRows("godiff-fips-ecdh-private-key-public-key", len(expected), input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean embedded public-key address profiles matched per package\n", len(expected))
}
