package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/operand-set-const/review/testdata/review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewOperandSetConst", fixture); err != nil {
		log.Fatal(err)
	}
	rows := strings.NewReader("7 17 2 1 49 101\n0 0 2 3 39 206 187 39\n4 21 1 5 110 97 109 101\n")
	want := []string{"0 0 string:111,108,100", "4 21 int:955", "panic"}
	for i, got := range check.LeanRows("godiff-go-types-operand-set-const", len(want), rows) {
		if got != want[i] {
			log.Fatalf("operand constant control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent operand constant controls")
}
