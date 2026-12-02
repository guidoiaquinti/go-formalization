package main

import (
	"bytes"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []string
	for strict, policy := range []string{"off", "only"} {
		if err := os.Setenv("GODEBUG", "fips140="+policy); err != nil {
			log.Fatal(err)
		}
		if err := check.TestInPackage("crypto/ecdh", "TestGoLeanNistGenerateKey", "difftest/crypto/ecdh/nist-generate-key/testdata/generate_test.go"); err != nil {
			log.Fatal(err)
		}
		for custom := range 2 {
			for inputDefault := range 2 {
				for failure := range 2 {
					fmt.Fprintln(&wire, strict, custom, inputDefault, failure)
					caller := custom == 1 && inputDefault == 0
					switch {
					case strict == 1 && caller:
						expected = append(expected, "crypto/ecdh: only crypto/rand.Reader is allowed in FIPS 140-only mode")
					case failure == 1:
						expected = append(expected, "injected error")
					case caller:
						expected = append(expected, "caller public")
					default:
						expected = append(expected, "system public")
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-ecdh-nist-generate-key", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean NIST generation profiles matched\n", len(expected))
}
