package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/type-params-by-id-swap/review/testdata/state_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewTypeParamsByIdSwap", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 2 0 -1 1\n1 1 0 -1 1\n1 2 0 -1 1\n0 3 0 -1 1\n-1 2 0 -1 1\n")
	want := []string{"ok:1,-1,0", "ok:0,-1,1", "ok:0,1,-1", "panic:0,-1,1", "panic:0,-1,1"}
	for i, got := range check.LeanRows("godiff-go-types-type-params-by-id-swap", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean Swap = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("5 independent typeParamsById.Swap controls passed in Go and Lean")
}
