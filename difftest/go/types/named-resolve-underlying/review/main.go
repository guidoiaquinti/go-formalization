package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/named-resolve-underlying/review/testdata/cache_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewNamedResolveUnderlying", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("2 -1 -1 -1\n2 4 -1 -1\n2 -1 4 -1\n")
	want := []string{"2,2,2;2,2,2", "4,-1,-1;4,-1,-1", "4,4,-1;4,4,-1"}
	for i, got := range check.LeanRows("godiff-go-types-named-resolve-underlying", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean resolution = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("3 independent Named.resolveUnderlying traces passed in Go and Lean")
}
