package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	// SHA-1 produces a 160-bit digest and processes 512-bit blocks.
	const want = "20 64"
	if got := check.LeanRows("godiff-sha1-digest-metadata", 1, nil)[0]; got != want {
		log.Fatalf("Lean size and block size %q, expected %q", got, want)
	}
	if err := check.TestInPackage("crypto/sha1", "TestGoLeanDigestMetadata", "difftest/crypto/sha1/digest-metadata/testdata/metadata_test.go"); err != nil {
		log.Fatal(err)
	}
}
