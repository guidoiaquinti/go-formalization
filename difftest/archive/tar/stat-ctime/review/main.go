package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/archive/tar/stat-ctime/review/testdata/review_test.go"
	if err := check.TestInPackage("archive/tar", "TestGoLeanReviewStatCtime", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("6 8 2 1 -1 999999999\n2 1 6 8 -1 999999999\n")
	want := []string{"-1 999999999", "-1 999999999"}
	for i, got := range check.LeanRows("godiff-tar-stat-ctime", len(want), input) {
		if got != want[i] {
			log.Fatalf("statCtime control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent change timestamp controls")
}
