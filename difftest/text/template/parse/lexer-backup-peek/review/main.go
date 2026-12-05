package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/text/template/parse/lexer-backup-peek/review/testdata/review_test.go"
	if err := check.TestInPackage("text/template/parse", "TestGoLeanLexerBackupPeekReview", fixture); err != nil {
		log.Fatal(err)
	}
}
