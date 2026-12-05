package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/pool-put/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanPoolPut",
		dir+"export_test.go", dir+"put_test.go"); err != nil {
		log.Fatal(err)
	}
	// Tags 0 and 1 denote nil and a non-nil interface holding a typed nil.
	var input strings.Builder
	var expected []string
	for _, value := range []int{0, 1, 2} {
		for _, private := range []int{0, 3} {
			for _, shared := range []string{"", " 4 5"} {
				fmt.Fprintf(&input, "%d %d%s\n", value, private, shared)
				switch {
				case value == 0:
					expected = append(expected, fmt.Sprintf("%d%s", private, shared))
				case private == 0:
					expected = append(expected, fmt.Sprintf("%d%s", value, shared))
				default:
					expected = append(expected, fmt.Sprintf("%d %d%s", private, value, shared))
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-sync-pool-put", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean local storage profiles matched; Go also checked nil Put on a nil receiver\n", len(expected))
}
