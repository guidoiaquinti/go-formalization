package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/type-params-by-id-less/review/testdata/ordering_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewTypeParamsByIdLess", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("1 18446744073709551615\n18446744073709551615 1\n1 1\n-1 18446744073709551615\n18446744073709551615 -1\n")
	want := []string{"true", "false", "false", "panic", "panic"}
	for i, got := range check.LeanRows("godiff-go-types-type-params-by-id-less", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean Less = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("5 independent typeParamsById.Less controls passed in Go and Lean")
}
