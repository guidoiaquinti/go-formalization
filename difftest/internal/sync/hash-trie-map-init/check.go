package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/internal/sync/hash-trie-map-init/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanHashTrieInit",
		dir+"export_test.go", dir+"init_test.go"); err != nil {
		log.Fatal(err)
	}
	expected := []string{"0 0 0 0 | 0 0 0 0", "1 0 1 0 | 1 0 1 0", "1 1 1 1 | 1 1 1 1"}
	for i, got := range check.LeanRows("godiff-internal-sync-hash-trie-map-init", len(expected), strings.NewReader("0\n1\n2\n")) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("3 Go and Lean profiles matched per HashTrieMap initialization method")
}
