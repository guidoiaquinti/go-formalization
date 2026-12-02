package main

import (
	"bytes"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var wire bytes.Buffer
	var want []string
	customOutcomes := []string{"EOF", "unexpected EOF", "injected error", "injected error",
		"key custom", "key custom", "key custom"}
	for policy, mode := range []string{"off", "only"} {
		if err := os.Setenv("GODEBUG", "fips140="+mode); err != nil {
			return err
		}
		if err := check.TestInPackage("crypto/ecdh", "TestGoLeanX25519GenerateKey", "difftest/crypto/ecdh/x25519-generate-key/testdata/generate_test.go"); err != nil {
			return err
		}
		for custom := range 2 {
			for profile, customOutcome := range customOutcomes {
				fmt.Fprintln(&wire, policy, custom, profile)
				switch {
				case policy == 1:
					want = append(want, "crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode")
				case custom == 0:
					want = append(want, "key system")
				default:
					want = append(want, customOutcome)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-ecdh-x25519-generate-key", len(want), &wire) {
		if got != want[i] {
			return fmt.Errorf("profile %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d X25519 reader and policy profiles matched per receiver\n", len(want))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
