package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/ecdsa", "TestGoLeanCurveToECDH",
		"difftest/crypto/ecdsa/curve-to-ecdh/testdata/curve_test.go"); err != nil {
		log.Fatal(err)
	}
	expected := []string{"256", "384", "521", "nil", "nil", "nil", "nil", "nil", "nil"}
	for i, got := range check.LeanRows("godiff-ecdsa-curve-to-ecdh", len(expected), strings.NewReader("0\n1\n2\n3\n4\n5\n6\n7\n8\n")) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean ECDSA curve dispatch profiles matched\n", len(expected))
}
