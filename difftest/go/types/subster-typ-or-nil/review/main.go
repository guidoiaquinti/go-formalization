package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/subster-typ-or-nil/review/testdata/subster_typ_or_nil_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanSubsterTypOrNilReview", fixture); err != nil {
		log.Fatal(err)
	}
	const input = "7 -1 -1\n7 0 12\n7 9 9\n7 19 -1\n"
	want := []string{"7", "12", "9", "runtime panic"}
	for i, got := range check.LeanRows("godiff-go-types-subster-typ-or-nil", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("Lean type row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Go and Lean passed %d type identity and panic controls.\n", len(want))
}
