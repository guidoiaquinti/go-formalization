package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/operand-is-nil/review/testdata/review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewOperandIsNil", fixture); err != nil {
		log.Fatal(err)
	}
	const rows = "7 1\n7 0\n8 1\n-1\n"
	want := []string{"true", "false", "false", "panic"}
	for i, got := range check.LeanRows("godiff-go-types-operand-is-nil", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("operand nil control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent operand nil controls")
}
