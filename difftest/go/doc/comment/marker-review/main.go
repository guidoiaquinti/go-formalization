package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/comment/marker-review/testdata/markers_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanMarkerReview", fixture); err != nil {
		log.Fatal(err)
	}
}
