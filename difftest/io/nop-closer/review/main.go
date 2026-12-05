package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/nop-closer/"
	if err := check.TestInPackage("io", "TestGoLeanReviewPlainNopClose", dir+"testdata/export_test.go", dir+"review/testdata/review_close_test.go"); err != nil {
		log.Fatal(err)
	}
	want := []string{"27 plain true 27", "-3 plain true -3"}
	for i, got := range check.LeanRows("godiff-io-nop-closer", len(want), strings.NewReader("27 0\n-3 0\n")) {
		if got != want[i] {
			log.Fatalf("nopCloser.Close control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed the repeated plain Close controls")
}
