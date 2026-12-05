package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/operand-types/review/testdata/operand_types_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewOperandTypes", fixture); err != nil {
		log.Fatal(err)
	}
	const input = "0\n0 6 0 1 5 8 6\n0 6 0 -1 1\n0 -1\n0 1 0 1\n"
	wants := []string{"nil", "6,0,1,5,8,6", "panic", "panic", "1,0,1"}
	for i, got := range check.LeanRows("godiff-go-types-operand-types", len(wants), strings.NewReader(input)) {
		if got != wants[i] {
			log.Fatalf("operand types row %d: got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go passed nilness, identity and panic controls; Lean passed five fixed witnesses")
}
