package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/des", "TestGoLeanDESBlockSize", "difftest/crypto/des/block-size/testdata/block_size_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-des-block-size", 3, strings.NewReader("0\n1\n1\n")) {
		if got != "8|8" {
			log.Fatalf("profile %d: Lean %q, want 8|8", i, got)
		}
	}
	fmt.Println("3 Go and Lean DES block size profiles matched per method")
}
