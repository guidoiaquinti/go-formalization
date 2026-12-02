package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/internal/fips140/ecdh", "TestGoLeanExchange",
		"difftest/crypto/internal/fips140/ecdh/ecdh/testdata/exchange_test.go"); err != nil {
		log.Fatal(err)
	}
	expected := []string{"crypto/ecdh: mismatched curves", "crypto/ecdh: mismatched curves",
		"crypto/ecdh: public key is the identity element", "parse", "multiply", "encode", "42"}
	for i, got := range check.LeanRows("godiff-fips-ecdh-exchange", len(expected), strings.NewReader("0\n1\n2\n3\n4\n5\n6\n")) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean FIPS ECDH stage profiles matched\n", len(expected))
}
