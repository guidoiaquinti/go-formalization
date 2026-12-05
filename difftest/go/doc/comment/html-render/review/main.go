package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/comment/html-render/review/testdata/html_render_review_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanHTMLRenderReview", fixture); err != nil {
		log.Fatal(err)
	}
}
