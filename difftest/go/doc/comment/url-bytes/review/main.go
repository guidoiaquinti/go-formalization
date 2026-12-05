package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/comment/url-bytes/testdata/url_bytes_review_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanURLBytesReview", fixture); err != nil {
		log.Fatal(err)
	}
}
