package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/ecdh", "TestGoLeanNistECDH", "difftest/crypto/ecdh/nist-ecdh/testdata/ecdh_test.go"); err != nil {
		log.Fatal(err)
	}
	var wire bytes.Buffer
	var expected []string
	for receiver := range 3 {
		for local := range 3 {
			for remote := range 3 {
				for mode := range 5 {
					fmt.Fprintln(&wire, receiver, local, remote, mode)
					want := "panic"
					if receiver == 2 && local != 0 && remote != 0 {
						want = fmt.Sprintf("delegate %d %d %d", local-1, remote-1, mode)
					}
					expected = append(expected, want)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-ecdh-nist-ecdh", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean NIST ECDH dispatch profiles matched\n", len(expected))
}
