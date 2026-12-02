package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanNewOFB", "difftest/crypto/cipher/new-ofb/testdata/new_ofb_test.go"); err != nil {
		log.Fatal(err)
	}
	var wire bytes.Buffer
	var expected []string
	for fips := range 2 {
		for _, size := range []int{-2, -1, 0, 1, 16, 511, 512, 513} {
			for _, length := range []int{0, 1, 2, 15, 16, 17, 510, 511, 512, 513, 514} {
				fmt.Fprintln(&wire, fips, size, length)
				switch {
				case fips == 1:
					expected = append(expected, "prohibited|0")
				case size == -1:
					expected = append(expected, "callback|1")
				case size != length:
					expected = append(expected, "invalid|1")
				default:
					expected = append(expected, fmt.Sprintf("ok:%d|1", max(512, size)))
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-new-ofb", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean OFB constructor profiles matched\n", len(expected))
}
