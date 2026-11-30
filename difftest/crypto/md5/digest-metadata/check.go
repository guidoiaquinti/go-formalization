package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	// MD5 produces a 128-bit digest and processes 512-bit blocks.
	const want = "16 64"
	if got := check.LeanRows("godiff-md5-digest-metadata", 1, nil)[0]; got != want {
		log.Fatalf("Lean size and block size %q, expected %q", got, want)
	}
	if err := check.TestInPackage("crypto/md5", "TestGoLeanDigestMetadata", "difftest/crypto/md5/digest-metadata/testdata/metadata_test.go"); err != nil {
		log.Fatal(err)
	}
}
