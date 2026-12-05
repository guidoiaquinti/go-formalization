package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/internal/sync/new-indirect-node/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanNewIndirectNode",
		dir+"export_test.go", dir+"node_test.go"); err != nil {
		log.Fatal(err)
	}
	expected := []string{"false false false 16 16 | 0 nil true true", "true false false 16 16 | 1 42 true true"}
	for i, got := range check.LeanRows("godiff-internal-sync-new-indirect-node", len(expected), strings.NewReader("0\n1\n")) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("2 Go and Lean profiles matched per node constructor")
}
