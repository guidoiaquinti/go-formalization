package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/type-id-string/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewTypeIDString", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("40 0 9 40 42 43 44 2 6\n42 0 9 40 42 43 44 2 6\n41 0 9 40 42 43 44 2 6\n0 0 9 0 42 43 44 2 6\n-1 0 9 40 42 43 44 2 6\n")
	want := []string{":", ":[9]int", ":<nil>", ":<nil>", ":<nil>"}
	for i, got := range check.LeanRows("godiff-gob-type-id-string", len(want), input) {
		if got != want[i] {
			log.Fatalf("type ID display control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent type ID display controls")
}
