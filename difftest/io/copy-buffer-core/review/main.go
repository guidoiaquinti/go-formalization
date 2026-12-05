package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/copy-buffer-core/"
	if err := check.TestInPackage("io", "TestGoLeanReviewBufferedCopy", dir+"testdata/export_test.go", dir+"review/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
	const row = "0 2 0 2 0 3 1 1 3 1 0 1 0\n"
	if got := check.LeanRows("godiff-io-copy-buffer-core", 1, strings.NewReader(row))[0]; got != "3 3" {
		log.Fatalf("buffered copy control returned %q, want count 3 and write error 3", got)
	}
	fmt.Println("Go and Lean passed buffered prefix and writer precedence controls")
}
