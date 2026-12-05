package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/archive/tar/stat-atime/review/testdata/review_test.go"
	if err := check.TestInPackage("archive/tar", "TestGoLeanReviewStatAtime", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("1600000000 123456789 1600000031 987654321 1600000111 17\n-1 999999999 2 0 3 1\n")
	want := []string{"1600000000 123456789", "-1 999999999"}
	for i, got := range check.LeanRows("godiff-tar-stat-atime", len(want), input) {
		if got != want[i] {
			log.Fatalf("statAtime control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent access timestamp controls")
}
