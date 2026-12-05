package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/operand-invalidate/review/testdata/invalidate_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewOperandInvalidate", fixture); err != nil {
		log.Fatal(err)
	}
	const input = "-1\n0 89\n4 -19\n128 71\n255 -123\n"
	wants := []string{"panic", "0 89", "0 -19", "0 71", "0 -123"}
	for i, got := range check.LeanRows("godiff-go-types-operand-invalidate", len(wants), strings.NewReader(input)) {
		if got != wants[i] {
			log.Fatalf("operand row %d: got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go passed repeated invalidation, metadata and panic controls; Lean passed five fixed witnesses")
}
