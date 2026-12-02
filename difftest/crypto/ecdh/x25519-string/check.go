package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/ecdh", "TestGoLeanX25519String", "difftest/crypto/ecdh/x25519-string/testdata/string_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-ecdh-x25519-string", 4, strings.NewReader("0\n1\n1\n2\n")) {
		want := "X25519"
		if i == 3 {
			want = "singleton"
		}
		if got != want {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Println("3 X25519 label profiles and the singleton identity profile matched Go and Lean")
}
