package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const keyCount = 5
	var wire bytes.Buffer
	fmt.Fprintln(&wire, 0)
	for subset := range 1 << keyCount {
		fmt.Fprint(&wire, 1)
		for key := range keyCount {
			if subset&(1<<key) != 0 {
				fmt.Fprint(&wire, " ", key)
			}
		}
		fmt.Fprintln(&wire)
	}
	const dir = "difftest/internal/sync/hash-trie-map-clear/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanHashTrieClear",
		dir+"export_test.go", dir+"clear_test.go"); err != nil {
		log.Fatal(err)
	}
	const profiles = 1 + 1<<keyCount
	for i, got := range check.LeanRows("godiff-internal-sync-hash-trie-map-clear", profiles, &wire) {
		if got != "1 0 2 0" {
			log.Fatalf("profile %d: unexpected Lean root sequence %q", i, got)
		}
	}
	fmt.Printf("%d Go and Lean HashTrieMap.Clear profiles matched\n", profiles)
}
