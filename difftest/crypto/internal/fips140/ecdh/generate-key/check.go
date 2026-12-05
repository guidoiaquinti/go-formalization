package main

import (
	"bytes"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	for _, mode := range []string{"off", "on"} {
		if err := os.Setenv("GODEBUG", "fips140="+mode); err != nil {
			log.Fatal(err)
		}
		if err := check.TestInPackage("crypto/internal/fips140/ecdh", "TestGoLeanGenerateKey",
			"difftest/crypto/internal/fips140/ecdh/generate-key/testdata/generate_test.go"); err != nil {
			log.Fatal(err)
		}
	}
	var input bytes.Buffer
	var expected []string
	for _, curve := range []int{256, 521} {
		for profile := range 4 {
			fmt.Fprintln(&input, curve, profile)
			want := "reader error"
			if profile == 1 || profile == 2 {
				var result bytes.Buffer
				fmt.Fprint(&result, "key 0 66")
				for range (curve+7)/8 - 2 {
					fmt.Fprint(&result, " 0")
				}
				want = result.String()
			}
			expected = append(expected, want)
		}
	}
	for i, got := range check.LeanRows("godiff-fips-ecdh-generate-key", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic Go and Lean FIPS ECDH generation profiles matched in each FIPS mode\n", len(expected))
}
