package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/clone-var/review/testdata/clone_var_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanCloneVarReview", fixture); err != nil {
		log.Fatal(err)
	}
	const input = "19 0 7 0 41 13 1\n20 9 0 19 41 13 1\n0 9\n"
	want := []string{"separate:0,19,41,13,1", "separate:9,19,41,13,1", "nil pointer panic"}
	for i, got := range check.LeanRows("godiff-go-types-clone-var", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("Lean cloneVar row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed cloneVar origin and metadata controls.")
}
