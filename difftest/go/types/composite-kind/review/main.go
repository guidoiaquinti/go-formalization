package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/composite-kind/review/testdata/composite_kind_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanCompositeKindReview", fixture); err != nil {
		log.Fatal(err)
	}
	const input = "0\n1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n2\n6\n"
	want := []string{"", "array", "slice", "struct", "pointer", "func", "interface", "map", "chan", "tuple", "union", "slice", "interface"}
	for i, got := range check.LeanRows("godiff-go-types-composite-kind", len(want), strings.NewReader(input)) {
		if got != "kind:"+want[i] {
			log.Fatalf("Lean kind row %d = %q, want %q", i+1, got, "kind:"+want[i])
		}
	}
	fmt.Printf("Go and Lean passed %d underlying-kind controls.\n", len(want))
}
