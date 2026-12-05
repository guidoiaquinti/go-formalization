package main

import (
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/assign-op/review/testdata/assign_op_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanAssignOpReview", fixture); err != nil {
		log.Fatal(err)
	}
	input := fmt.Sprintf("%d\n-1\n3\n22\n23\n32\n33\n34\n89\n%d\n", math.MinInt, math.MaxInt)
	want := []string{"0", "0", "0", "0", "12", "21", "22", "0", "0", "0"}
	for i, got := range check.LeanRows("godiff-go-types-assign-op", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("Lean assignment row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed ten compound-assignment token controls.")
}
