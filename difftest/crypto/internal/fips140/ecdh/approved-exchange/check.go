package main

import (
	"bytes"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := os.Setenv("GODEBUG", "fips140=on"); err != nil {
		log.Fatal(err)
	}
	if err := check.TestInPackage("crypto/internal/fips140/ecdh", "TestGoLeanApprovedExchange",
		"difftest/crypto/internal/fips140/ecdh/approved-exchange/testdata/exchange_test.go"); err != nil {
		log.Fatal(err)
	}
	var wire bytes.Buffer
	var expected []string
	for state := range 3 {
		for outcome := range 3 {
			fmt.Fprintln(&wire, state, outcome)
			expected = append(expected, fmt.Sprintf("%t %d", state != 2, outcome))
		}
	}
	for i, got := range check.LeanRows("godiff-fips-ecdh-approved-exchange", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean FIPS ECDH approval profiles matched\n", len(expected))
}
