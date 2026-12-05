package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/operand-mode/review/testdata/operand_mode_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewOperandMode", fixture); err != nil {
		log.Fatal(err)
	}
	const input = "-1\n0\n1\n4\n11\n12\n128\n255\n"
	wants := []string{"panic panic", "0 false", "1 true", "4 true", "11 true", "12 true", "128 true", "255 true"}
	for i, got := range check.LeanRows("godiff-go-types-operand-mode", len(wants), strings.NewReader(input)) {
		if got != wants[i] {
			log.Fatalf("operand row %d: got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go and Lean passed eight exact operand reviewer witnesses per method")
}
