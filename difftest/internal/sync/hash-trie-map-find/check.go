package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []string
	for key := range 5 {
		for mode := range 3 {
			fmt.Fprintln(&wire, key, mode, strconv.IntSize/4)
			want := "miss"
			if key < 2 && mode != 2 {
				want = fmt.Sprintf("hit %d", strconv.IntSize-8)
			}
			expected = append(expected, want)
		}
	}
	const dir = "difftest/internal/sync/hash-trie-map-find/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanHashTrieFind",
		dir+"export_test.go", dir+"find_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-internal-sync-hash-trie-map-find", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean HashTrieMap.find profiles matched\n", len(expected))
}
