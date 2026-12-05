package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/node-queue-len/review/testdata/observer_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewNodeQueueLen", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 0\n3 3\n3 5\n0 3\n4 4\n")
	want := []string{"0", "3", "3", "0", "4"}
	for i, got := range check.LeanRows("godiff-go-types-node-queue-len", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean Len = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("5 independent nodeQueue.Len controls passed in Go and Lean")
}
