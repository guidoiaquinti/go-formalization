package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/node-queue-push/review/testdata/panic_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewNodeQueuePush", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("1 -1\n1 2 3 2 -1 4 55\n2 2 3 2 -1 4 55\n")
	want := []string{"unreachable:-1", "unreachable:2,3,2,-1,4,55", "unreachable:2,3,2,-1,4,55"}
	for i, got := range check.LeanRows("godiff-go-types-node-queue-push", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean Push = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("3 independent nodeQueue.Push controls passed in Go and Lean")
}
