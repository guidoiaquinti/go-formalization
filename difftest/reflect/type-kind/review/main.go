package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/reflect/type-kind/"
	if err := check.TestInPackage("reflect", "TestGoLeanRtypeKindReview", dir+"testdata/bridge_test.go",
		dir+"review/testdata/kind_review_test.go"); err != nil {
		log.Fatal(err)
	}
	const input = "25 0\n25 255\n22 8\n23 4\n17 1\n"
	want := []string{"25", "25", "22", "23", "17"}
	for i, got := range check.LeanRows("godiff-reflect-type-kind", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("Lean kind row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed five kind and flag controls.")
}
