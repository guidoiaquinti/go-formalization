package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/internal/sync/node-entry/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanNodeEntry",
		dir+"export_test.go", dir+"node_test.go"); err != nil {
		log.Fatal(err)
	}
	expected := []string{
		"nil receiver | nil receiver",
		"entry 1 | called indirect on entry node",
		"called entry on non-entry node | indirect 1",
	}
	for i, got := range check.LeanRows("godiff-internal-sync-node-entry", len(expected), strings.NewReader("0\n1\n2\n")) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("3 Go and Lean receiver profiles matched per node conversion")
}
