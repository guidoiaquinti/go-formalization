package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/pool-dequeue-push-head/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanPoolDequeuePushHead",
		dir+"push_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	for _, head := range []uint32{0, 1, 0xfffffffe, 0xffffffff} {
		for _, capacity := range []uint32{1, 2, 4, 8} {
			for distance := uint32(0); distance <= capacity; distance++ {
				for _, occupied := range []int{0, 1} {
					for _, value := range []int{0, 7} {
						fmt.Fprintf(&input, "%d %d %d %d %d\n", head, head-distance, capacity, occupied, value)
						want := "rejected"
						if distance < capacity && occupied == 0 {
							stored := value
							if value == 0 {
								stored = 1
							}
							want = fmt.Sprintf("%d %d %d", head+1, head%capacity, stored)
						}
						expected = append(expected, want)
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-sync-pool-dequeue-push-head", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean pushHead profiles matched\n", len(expected))
}
