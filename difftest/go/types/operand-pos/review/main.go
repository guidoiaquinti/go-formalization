package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/operand-pos/review/testdata/review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewOperandPos", fixture); err != nil {
		log.Fatal(err)
	}
	const rows = "-1\n0 0 0\n0 2 -47\n0 3 133\n255 4 200\n"
	want := []string{"0 receiver-panic", "0 pos 0", "1 pos -47", "1 expression-panic 133", "1 expression-panic 200"}
	for i, got := range check.LeanRows("godiff-go-types-operand-pos", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("operand position control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed nil, invalidated and callback operand position controls")
}
