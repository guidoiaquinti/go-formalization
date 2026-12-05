package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/node-queue-pop/review/testdata/review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanNodeQueuePopReview", fixture); err != nil {
		log.Fatal(err)
	}
	const row = "3 0 1 0 2 1\n"
	const want = "0,2,5,0,1,0,2,1,-1,31,32/1,1,5,0,1,0,2,1,-1,-1,32/0,0,5,0,1,0,2,1,-1,-1,32"
	got := check.LeanRows("godiff-go-types-node-queue-pop", 1, strings.NewReader(row))[0]
	if got != want {
		log.Fatalf("Lean queue trace returned %q, want %q", got, want)
	}
	fmt.Println("Independent NodeQueue.Pop subslice and shared-node trace passed")
}
