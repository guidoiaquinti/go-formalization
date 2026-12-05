package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/float32-from-bits/review/testdata/cutoff_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanFloat32FromBitsReview", fixture); err != nil {
		log.Fatal(err)
	}
}
