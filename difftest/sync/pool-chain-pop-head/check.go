package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/pool-chain-pop-head/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanPoolChainPopHead",
		dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	for length, cases := 0, 1; length <= 4; length, cases = length+1, cases*3 {
		for code := range cases {
			input.WriteByte('0')
			want, tailWant := "empty", "empty"
			last := 0
			for i, digits := 0, code; i < length; i, digits = i+1, digits/3 {
				tag := digits % 3
				if tag == 2 {
					tag += i
				}
				fmt.Fprintf(&input, " %d", tag)
				if tag != 0 {
					tailWant, last = strconv.Itoa(tag), i
					if want == "empty" {
						want = tailWant
					}
				}
			}
			input.WriteByte('\n')
			expected = append(expected, fmt.Sprintf("%s | %s %d", want, tailWant, max(0, length-1-last)))
		}
	}
	for i, got := range check.LeanRows("godiff-sync-pool-chain-pop-head", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean chain profiles per pop operation matched\n", len(expected))
}
