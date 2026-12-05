package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []string
	for populated := range 2 {
		for query := range 6 {
			fmt.Fprintln(&wire, populated, query)
			found := populated == 1 && query < 3
			value := 0
			if found {
				value = query * 21
			}
			row := fmt.Sprintf("%d %t", value, found)
			expected = append(expected, row+" | "+row+" | "+row+" | "+row+" | 0 false")
		}
	}
	const dir = "difftest/internal/sync/hash-trie-map-load/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanHashTrieLoad",
		dir+"export_test.go", dir+"load_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-internal-sync-hash-trie-map-load", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean base profiles matched, including three lookupWithValue modes each\n", len(expected))
}
