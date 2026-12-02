package main

import (
	"bytes"
	"fmt"
	"log"
	"math"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanNewGCMFallback", "difftest/crypto/cipher/new-gcm-fallback/testdata/fallback_test.go"); err != nil {
		log.Fatal(err)
	}
	var wire bytes.Buffer
	var expected []string
	for kind := range 4 {
		for _, nonce := range []int{math.MinInt, -1, 0, 1, 12, math.MaxInt} {
			for tag := 11; tag <= 17; tag++ {
				fmt.Fprintln(&wire, kind, nonce, tag)
				switch {
				case tag < 12 || tag > 16:
					expected = append(expected, "tag")
				case nonce <= 0:
					expected = append(expected, "nonce")
				case kind >= 2:
					expected = append(expected, fmt.Sprintf("custom:%d:%d", nonce, tag))
				case kind == 1:
					expected = append(expected, "block")
				default:
					expected = append(expected, fmt.Sprintf("fallback:%d:%d", nonce, tag))
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-new-gcm-fallback", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean GCM fallback profiles matched\n", len(expected))
}
