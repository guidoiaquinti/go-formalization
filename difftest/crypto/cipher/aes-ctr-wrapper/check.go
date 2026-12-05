package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanAESCTRWrapper",
		"difftest/crypto/cipher/aes-ctr-wrapper/testdata/wrapper_test.go"); err != nil {
		log.Fatal(err)
	}
	var input bytes.Buffer
	var expected []string
	for stream := range 3 {
		for profile := range 6 {
			outcome := 0
			if stream == 0 || profile >= 4 {
				outcome = 1
			}
			row := fmt.Sprintf("%d %d %d %d", stream, profile, 6-profile, outcome)
			fmt.Fprintln(&input, row)
			expected = append(expected, row)
		}
	}
	for i, got := range check.LeanRows("godiff-aes-ctr-wrapper", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean AES CTR wrapper profiles matched\n", len(expected))
}
