package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/operand-type/review/testdata/review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewOperandType", fixture); err != nil {
		log.Fatal(err)
	}
	const rows = "0 513\n0 719\n255 719\n-1\n"
	want := []string{"513", "719", "719", "panic"}
	for i, got := range check.LeanRows("godiff-go-types-operand-type", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("operand control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent operand type controls")
}
