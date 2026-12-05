package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/pool-dequeue-pop-head/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanPoolDequeuePop",
		dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	for _, head := range []uint32{0, 1, 0xfffffffe, 0xffffffff} {
		for _, capacity := range []uint32{1, 2, 4, 8} {
			for distance := uint32(0); distance <= capacity; distance++ {
				for _, pair := range [][2]int{{7, 7}, {1, 0}} {
					tail := head - distance
					fmt.Fprintf(&input, "%d %d %d %d\n", head, tail, capacity, pair[0])
					want := "empty | empty"
					if distance != 0 {
						next := head - 1
						want = fmt.Sprintf("%d %d %d | %d %d %d", next, next%capacity, pair[1], tail+1, tail%capacity, pair[1])
					}
					expected = append(expected, want)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-sync-pool-dequeue-pop-head", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean profiles per pop operation matched\n", len(expected))
}
