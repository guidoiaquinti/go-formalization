package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func render(values []byte) string {
	octets := make([]string, len(values))
	for i, b := range values {
		octets[i] = strconv.Itoa(int(b))
	}
	return strings.Join(octets, ",")
}

func main() {
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanSliceForAppend", "difftest/crypto/cipher/slice-for-append/testdata/append_test.go"); err != nil {
		log.Fatal(err)
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanSliceForAppend", "difftest/crypto/cipher/slice-for-append/testdata/internal_append_test.go"); err != nil {
		log.Fatal(err)
	}
	if err := check.TestInPackage("crypto/internal/fips140/mlkem", "TestGoLeanSliceForAppend", "difftest/crypto/cipher/slice-for-append/testdata/mlkem_append_test.go"); err != nil {
		log.Fatal(err)
	}
	if err := check.TestInPackage("crypto/internal/fips140/mldsa", "TestGoLeanSliceForAppend", "difftest/crypto/cipher/slice-for-append/testdata/mldsa_append_test.go"); err != nil {
		log.Fatal(err)
	}
	if err := check.TestInPackage("crypto/tls", "TestGoLeanSliceForAppend", "difftest/crypto/cipher/slice-for-append/testdata/tls_append_test.go"); err != nil {
		log.Fatal(err)
	}
	var wire bytes.Buffer
	var expected []string
	for capacity := range 9 {
		for length := 0; length <= capacity; length++ {
			for extra := -2; extra <= 8; extra++ {
				fmt.Fprintln(&wire, capacity, length, extra)
				if extra < 0 {
					expected = append(expected, "panic")
					continue
				}
				head := make([]byte, length+extra)
				reused := len(head) <= capacity
				populated := length
				if reused {
					populated = len(head)
				}
				for i := range populated {
					head[i] = byte(i + 1)
				}
				expected = append(expected, fmt.Sprintf("%t|%s|%s", reused, render(head), render(head[length:])))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-slice-for-append", len(expected), &wire) {
		if got != strings.Join([]string{expected[i], expected[i], expected[i], expected[i], expected[i]}, ";") {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean append profiles matched per package\n", len(expected))
}
