package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("go/types", "TestGoLeanReviewDependencyMarker", "difftest/go/types/dependency-marker/testdata/review_dependency_marker_test.go"); err != nil {
		log.Fatal(err)
	}
	const rows = "0 0\n0 1\n1 0\n1 1\n2 0\n2 1\n"
	want := []string{"0", "1", "0", "1", "0", "1"}
	for i, got := range check.LeanRows("godiff-go-types-dependency-marker", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("marker control row %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Six dependency marker reviewer controls passed")
}
