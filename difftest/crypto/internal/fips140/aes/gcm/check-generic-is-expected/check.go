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
		"TestGoLeanGCMCheckGeneric",
		"difftest/crypto/internal/fips140/aes/gcm/check-generic-is-expected/testdata/guard_test.go",
	); err != nil {
		log.Fatal(err)
	}
	if err := check.TestInPackage(
		"crypto/internal/fips140/aes",
		"TestGoLeanAESCheckGeneric",
		"difftest/crypto/internal/fips140/aes/gcm/check-generic-is-expected/testdata/aes_guard_test.go",
	); err != nil {
		log.Fatal(err)
	}
	const suffix = "internal error: using generic implementation despite hardware support"
	want := []string{"ok|ok", "gcm: " + suffix + "|crypto/aes: " + suffix}
	for i, got := range check.LeanRows("godiff-aes-gcm-check-generic", len(want), strings.NewReader("0\n1\n")) {
		if got != want[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Println("2 Lean guard outcomes matched per package; Go exercised the generic and available hardware profiles")
}
