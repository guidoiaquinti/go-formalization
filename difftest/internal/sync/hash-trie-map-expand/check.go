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
	for depth := range strconv.IntSize/4 - 1 {
		for oldSlot := range 16 {
			for newSlot := range 16 {
				fmt.Fprintln(&wire, depth, oldSlot, newSlot)
				want := "collision"
				if oldSlot != newSlot {
					want = fmt.Sprintf("split %d %d %d", depth, oldSlot, newSlot)
				}
				expected = append(expected, want)
			}
		}
	}
	const dir = "difftest/internal/sync/hash-trie-map-expand/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanHashTrieExpand",
		dir+"export_test.go", dir+"expand_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-internal-sync-hash-trie-map-expand", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean HashTrieMap.expand profiles matched\n", len(expected))
}
