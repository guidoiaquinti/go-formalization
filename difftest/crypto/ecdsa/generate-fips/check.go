package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/crypto/ecdsa/generate-fips/testdata/generate_test.go"
	if err := check.TestInPackage("crypto/ecdsa", "TestGoLeanECDSAGenerateFIPS", fixture); err != nil {
		log.Fatal(err)
	}
	const successful = 50400
	const readerErrors = 8
	input := strings.NewReader(strings.Repeat("0\n", successful) + strings.Repeat("1\n2\n", readerErrors/2) + "3\n")
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-generate-fips", successful+readerErrors+1, input) {
		want := "converted"
		switch {
		case i == successful+readerErrors:
			want = "crypto/ecdsa: only crypto/rand.Reader is allowed in FIPS 140-only mode"
		case i >= successful && i%2 == 0:
			want = "reader"
		case i >= successful:
			want = "short reader"
		}
		if got != want {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d generated-key and %d reader-error profiles matched; Lean-only FIPS reader guard passed\n",
		successful, readerErrors)
}
