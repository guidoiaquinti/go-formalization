package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/checker-record-implicit/review/testdata/review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewRecordImplicit", fixture); err != nil {
		log.Fatal(err)
	}
	rows := strings.NewReader("1 0 3 3\n1 1 -1 3\n0 0 0 0\n0 -1 0 0\n")
	want := []string{"ok:3,1,-,-", "panic:0,1,-,-", "ok:disabled", "panic:disabled"}
	for i, got := range check.LeanRows("godiff-go-types-checker-record-implicit", len(want), rows) {
		if got != want[i] {
			log.Fatalf("implicit entry control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent implicit-use recording controls")
}
