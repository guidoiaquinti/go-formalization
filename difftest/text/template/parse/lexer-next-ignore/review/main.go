package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/text/template/parse/lexer-next-ignore/review/testdata/review_test.go"
	if err := check.TestInPackage("text/template/parse", "TestGoLeanLexerNextIgnoreReview", fixture); err != nil {
		log.Fatal(err)
	}
}
