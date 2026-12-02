package main

import (
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	got := check.LeanRows("godiff-sha1-new", 1, nil)[0]
	want := "1732584193,4023233417,2562383102,271733878,3285377520|0|0|0" + strings.Repeat(",0", 63)
	if got != want {
		log.Fatalf("Lean returned %q, want %q", got, want)
	}
	if err := check.TestInPackage("crypto/sha1", "TestGoLeanSHA1New", "difftest/crypto/sha1/new/testdata/new_test.go"); err != nil {
		log.Fatal(err)
	}
}
