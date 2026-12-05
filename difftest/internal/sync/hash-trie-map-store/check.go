package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []string
	for subset := range 16 {
		for target := range 4 {
			fmt.Fprint(&wire, target)
			var values []string
			for key := range 4 {
				present := subset&(1<<key) != 0
				if present {
					fmt.Fprint(&wire, " ", key)
				}
				switch {
				case key == target:
					values = append(values, "-1")
				case present:
					values = append(values, strconv.Itoa(10+key))
				default:
					values = append(values, "-")
				}
			}
			wire.WriteByte('\n')
			previous, actual := "-", "-1"
			loaded := subset&(1<<target) != 0
			if loaded {
				previous = strconv.Itoa(10 + target)
				actual = previous
			}
			state := strings.Join(values, " ")
			values[target] = actual
			retained := strings.Join(values, " ")
			values[target] = "-"
			remaining := strings.Join(values, " ")
			values[target] = previous
			initial := strings.Join(values, " ")
			swapState := initial
			if loaded {
				swapState = state
			}
			expected = append(expected, fmt.Sprintf("%s | %s %s | %s %t %s | %s %s | %s | %t %s | false %s | %t %s | false %s",
				state, previous, state, actual, loaded, retained, previous, remaining, remaining, loaded, remaining, initial, loaded, swapState, initial))
		}
	}
	const dir = "difftest/internal/sync/hash-trie-map-store/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanHashTrieStore",
		dir+"export_test.go", dir+"store_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-internal-sync-hash-trie-map-store", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean profiles matched per HashTrieMap update\n", len(expected))
}
