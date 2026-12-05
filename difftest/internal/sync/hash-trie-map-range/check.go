package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []string
	for populated := range 2 {
		for stop := range 5 {
			for panicAtStop := range 2 {
				fmt.Fprintln(&wire, populated, stop, panicAtStop)
				var trace []string
				outcome, iterOutcome := "returned", "true"
				if populated == 1 {
					for _, key := range []int{1, 0, 2, 3} {
						trace = append(trace, fmt.Sprint(key))
						if key == stop {
							iterOutcome = "false"
							if panicAtStop == 1 {
								outcome, iterOutcome = "panic", "panic"
							}
							break
						}
					}
				}
				expected = append(expected, strings.Join(append([]string{outcome}, trace...), " ")+" | "+strings.Join(append([]string{iterOutcome}, trace...), " "))
			}
		}
	}
	const dir = "difftest/internal/sync/hash-trie-map-range/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanHashTrieRange",
		dir+"export_test.go", dir+"range_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-internal-sync-hash-trie-map-range", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean profiles matched per HashTrieMap traversal method\n", len(expected))
}
