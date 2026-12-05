package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/nop-closer/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanNopCloser", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 0\n1 0\n2 0\n3 1\n4 1\n0 2\n")
	expected := []string{"0 plain true 0", "1 plain true 1", "2 plain true 2", "3 writerTo true 3", "4 writerTo true 4", "zero writerTo true 0"}
	for i, got := range check.LeanRows("godiff-io-nop-closer", len(expected), input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("Five NopCloser endpoint profiles and six close profiles matched in Go and Lean")
}
