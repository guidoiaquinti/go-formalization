package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/checker-cycle-error/review/testdata/review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanCycleErrorReview", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("1 3 2 1 1 1 65 10 0 0 1 66 6 1 1 1 67\n" +
		"2 3 2 1 1 1 65 10 0 0 1 66 6 1 1 1 67\n" +
		"0 1 6 1 1 1 67\n0 1 10 0 0 1 66\n")
	wants := []string{
		"-;10:invalid cycle in declaration of B;10:\tB refers to C;6:\tC refers to A;2:\tA refers to B",
		"2;6:invalid recursive type C;6:\tC refers to A;2:\tA refers to B;10:\tB refers to C",
		"0;6:invalid recursive type: C refers to itself",
		"-;10:invalid cycle in declaration: B refers to itself",
	}
	for i, got := range check.LeanRows("godiff-go-types-checker-cycle-error", len(wants), input) {
		if got != wants[i] {
			log.Fatalf("case %d: Lean got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("4 independent Checker.cycleError controls agreed")
}
