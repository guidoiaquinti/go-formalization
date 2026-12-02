package main

import (
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	got := check.LeanRows("godiff-md5-new", 1, nil)[0]
	want := "1732584193,4023233417,2562383102,271733878|0|0|0" + strings.Repeat(",0", 63)
	if got != want {
		log.Fatalf("Lean returned %q, want %q", got, want)
	}
	if err := check.TestInPackage("crypto/md5", "TestGoLeanMD5New", "difftest/crypto/md5/new/testdata/new_test.go"); err != nil {
		log.Fatal(err)
	}
}
