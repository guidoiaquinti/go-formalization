package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/archive/tar/append-sparse-entry/review/testdata/review_test.go"
	if err := check.TestInPackage("archive/tar", "TestGoLeanReviewSparseAppendCap", fixture); err != nil {
		log.Fatal(err)
	}
	rows := strings.NewReader("0 7 2 3 1\n1 7 2 1048575 3 1\n1 11 3 1048576 3 1\n")
	want := []string{"ok 3 1 7 2", "ok 1048576 3 1 7 2", "too-long"}
	for i, got := range check.LeanRows("godiff-tar-append-sparse-entry", len(want), rows) {
		if got != want[i] {
			log.Fatalf("sparse append control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent sparse append controls")
}
