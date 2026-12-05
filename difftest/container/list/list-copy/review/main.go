package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/container/list/list-copy/review/testdata/copy_test.go"
	if err := check.TestInPackage("container/list", "TestGoLeanListCopyReview", fixture); err != nil {
		log.Fatal(err)
	}
}
