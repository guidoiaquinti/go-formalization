package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/type-params-by-id-len/review/testdata/slots_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewTypeParamsByIdLen", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0\n4\n3 -1 0 0\n4 -1 0 0\n1 -1\n")
	want := []string{"0", "0", "3", "3", "1"}
	for i, got := range check.LeanRows("godiff-go-types-type-params-by-id-len", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean Len = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("5 independent typeParamsById.Len controls passed in Go and Lean")
}
