package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/ecdsa", "TestGoLeanBoringKeys",
		"difftest/crypto/ecdsa/boring-public-key/testdata/boring_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-ecdsa-boring-public-key", 3, strings.NewReader("0\n1\n2\n")) {
		if got != "boringcrypto: not available" {
			log.Fatalf("profile %d: unexpected Lean panic %q", i, got)
		}
	}
	fmt.Println("3 Go and Lean non-BoringCrypto ECDSA key stub profiles matched per declaration")
}
