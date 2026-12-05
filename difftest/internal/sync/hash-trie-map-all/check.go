package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/internal/sync/hash-trie-map-all/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanHashTrieAll",
		dir+"export_test.go", dir+"all_test.go"); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 -1 21 42 -1 63\n0 0 21 42 -1 63\n")
	expected := []string{"- 21 42 - 63", "0 21 42 - 63"}
	for i, got := range check.LeanRows("godiff-internal-sync-hash-trie-map-all", len(expected), input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("2 Go and Lean HashTrieMap.All profiles matched across 5 invocations each")
}
