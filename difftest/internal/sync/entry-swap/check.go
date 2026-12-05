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
	for size := 1; size <= 4; size++ {
		for key := range 5 {
			for _, value := range []int{0, -1} {
				fmt.Fprintln(&wire, size, key, value)
				previous := "-"
				if key < size {
					previous = fmt.Sprint(key * 21)
				}
				var row, unchanged, remaining []string
				for i := range size {
					next := i * 21
					if i == key {
						next = value
					}
					row = append(row, fmt.Sprintf("%d:%d", i, next))
					unchanged = append(unchanged, fmt.Sprintf("%d:%d", i, i*21))
					if i != key {
						remaining = append(remaining, unchanged[len(unchanged)-1])
					}
				}
				updated := strings.Join(row, " ")
				kept := strings.Join(unchanged, " ")
				deleted := strings.Join(append([]string{previous}, remaining...), " ")
				compareDelete := strings.Join(append([]string{fmt.Sprint(key < size)}, remaining...), " ")
				expected = append(expected, fmt.Sprintf("%s %s | %t %s | false %s | %s | %s | false %s",
					previous, updated, key < size, updated, kept, deleted, compareDelete, kept))
			}
		}
	}
	const dir = "difftest/internal/sync/entry-swap/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanEntrySwap",
		dir+"export_test.go", dir+"swap_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-internal-sync-entry-swap", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean base cases matched for the entry chain updates\n", len(expected))
}
