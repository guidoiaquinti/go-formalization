package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/ecdh", "TestGoLeanPrivateKeyECDH", "difftest/crypto/ecdh/private-key-ecdh/testdata/ecdh_test.go"); err != nil {
		log.Fatal(err)
	}
	var wire bytes.Buffer
	var expected []string
	for profile := range 8 {
		for callback := range 5 {
			fmt.Fprintln(&wire, profile, callback)
			switch profile {
			case 3, 4, 5:
				expected = append(expected, "crypto/ecdh: private key and public key curves do not match")
			case 7:
				expected = append(expected, fmt.Sprintf("delegate %d", callback))
			default:
				expected = append(expected, "panic")
			}
		}
	}
	for i, got := range check.LeanRows("godiff-ecdh-private-key-ecdh", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean ECDH dispatch profiles matched\n", len(expected))
}
