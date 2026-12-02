package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/ecdh", "TestGoLeanPublicKeyCurve", "difftest/crypto/ecdh/public-key-curve/testdata/curve_test.go"); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0\n1\n2\n3\n4 0\n4 1\n4 2\n4 3\n4 4\n5\n6\n7 0\n7 1\n7 2\n")
	want := []string{"panic", "nil interface", "nil nist", "nil x25519",
		"object 0", "object 1", "object 2", "object 3", "object 4", "panic|panic", "nil pointer|typed nil", "key 0|typed key 0", "key 1|typed key 1", "key 2|typed key 2"}
	for i, got := range check.LeanRows("godiff-ecdh-public-key-curve", len(want), input) {
		if got != want[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Println("Nine curve profiles per method and five profiles per public-key accessor matched Go and Lean")
}
