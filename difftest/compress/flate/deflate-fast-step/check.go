package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var want []string
	for _, capacity := range []int{128, 256} {
		for _, n := range []int{0, 1, 32, 33, 127, 128, 255, 256} {
			if n > capacity {
				continue
			}
			cutoff := n - n/16
			for _, count := range []int{0, max(0, cutoff-1), cutoff, min(n, cutoff+1), n} {
				for sync := range 2 {
					for fail := range 2 {
						fmt.Fprintln(&input, capacity, n, count, sync, fail)
						if n < capacity && (sync == 0 || n == 0) {
							want = append(want, fmt.Sprintf("0 false false %d 1 false", n))
							continue
						}
						small := n < capacity && n < 128
						block := 3
						switch {
						case small && n <= 32 || !small && count == 0:
							block = 1
						case small || count > cutoff:
							block = 2
						}
						want = append(want, fmt.Sprintf("%d %t %t 0 0 %t", block, !small, small, fail == 1))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-flate-deflate-fast-step", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("compress/flate", "TestGoLeanDeflateFastStep",
		"difftest/compress/flate/deflate-fast-step/testdata/step_test.go"); err != nil {
		log.Fatal(err)
	}
}
