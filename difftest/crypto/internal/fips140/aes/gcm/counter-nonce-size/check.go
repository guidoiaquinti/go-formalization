package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage(
		"crypto/internal/fips140/aes/gcm",
		"TestGoLeanCounterNonceSize",
		"difftest/crypto/internal/fips140/aes/gcm/counter-nonce-size/testdata/size_test.go",
	); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-aes-gcm-counter-nonce-size", 6, strings.NewReader("-1\n0\n1\n16\n24\n32\n")) {
		if got != "12|16|12|16" {
			log.Fatalf("profile %d: Lean %q, want 12|16|12|16", i, got)
		}
	}
	fmt.Println("6 Go and Lean counter-nonce profiles matched per accessor")
}
