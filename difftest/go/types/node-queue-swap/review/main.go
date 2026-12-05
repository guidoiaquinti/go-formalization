package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/node-queue-swap/review/testdata/alias_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewNodeQueueSwap", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 2 0 1 0\n2 0 0 1 0\n0 2 0 1 2\n1 1 0 2 1\n")
	want := []string{"0,1,0:0,31,32", "0,1,0:2,31,32", "2,1,0:2,31,0", "0,2,1:30,31,1"}
	for i, got := range check.LeanRows("godiff-go-types-node-queue-swap", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean swap = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("4 independent nodeQueue.Swap controls passed in Go and Lean")
}
