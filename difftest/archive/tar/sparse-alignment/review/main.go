package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/archive/tar/sparse-alignment/review/testdata/review_test.go"
	if err := check.TestInPackage("archive/tar", "TestGoLeanReviewSparseAlignment", fixture); err != nil {
		log.Fatal(err)
	}
	rows := strings.NewReader("2051 1 15 513 1024 1540 511\n2052 1540 511\n")
	want := []string{"2 1024 512 2048 3", "0"}
	for i, got := range check.LeanRows("godiff-tar-sparse-alignment", len(want), rows) {
		if got != want[i] {
			log.Fatalf("sparse alignment control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent sparse alignment controls")
}
