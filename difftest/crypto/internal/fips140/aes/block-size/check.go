package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanAESBlockSize", "difftest/crypto/internal/fips140/aes/block-size/testdata/block_size_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-fips-aes-block-size", 5, strings.NewReader("-1\n0\n16\n24\n32\n")) {
		if got != "16|16|16" {
			log.Fatalf("profile %d: Lean %q, want 16|16|16", i, got)
		}
	}
	fmt.Println("5 Go and Lean AES block size profiles matched per method")
}
