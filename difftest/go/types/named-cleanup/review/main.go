package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/named-cleanup/review/testdata/phase_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewNamedCleanup", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("1 0 -1 0 1 4\n1 1 -1 0 0 2\n1 0 2 15 0 2\n")
	want := []string{
		"false 15 4 1;false 15 4 -1",
		"false 0 -1 -1;false 0 -1 -1",
		"false 15 2 -1;false 15 2 -1",
	}
	for i, got := range check.LeanRows("godiff-go-types-named-cleanup", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean cleanup = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("3 independent Named.cleanup control traces passed in Go and Lean")
}
