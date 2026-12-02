package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/internal/fips140/ecdh", "TestGoLeanP256",
		"difftest/crypto/internal/fips140/ecdh/p256/testdata/p256_test.go"); err != nil {
		log.Fatal(err)
	}
	var inputs strings.Builder
	var expected []string
	for _, curve := range []struct {
		bits  int
		order string
	}{
		{224, "ffffffffffffffffffffffffffff16a2e0b8f03e13dd29455c5c2a3d"},
		{256, "ffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551"},
		{384, "ffffffffffffffffffffffffffffffffffffffffffffffffc7634d81f4372ddf581a0db248b0a77aecec196accc52973"},
		{521, "01fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa51868783bf2f966b7fcc0148f709a5d03bb5c9b8899c47aebb6fb71e91386409"},
	} {
		order, err := hex.DecodeString(curve.order)
		if err != nil {
			log.Fatal(err)
		}
		for profile := range 2 {
			fmt.Fprintln(&inputs, curve.bits, profile)
			if profile == 1 {
				order[0] = 0x5a
			}
			var want strings.Builder
			fmt.Fprintf(&want, "P-%d NewP%dPoint true true", curve.bits, curve.bits)
			for _, b := range order {
				fmt.Fprintf(&want, " %d", b)
			}
			expected = append(expected, want.String())
		}
	}
	for i, got := range check.LeanRows("godiff-fips-ecdh-p256", len(expected), strings.NewReader(inputs.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean FIPS curve profiles matched\n", len(expected))
}
