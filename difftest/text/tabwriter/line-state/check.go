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
	for prior := -1; prior <= 4; prior++ {
		for reusable := -1; reusable <= 4; reusable++ {
			first := prior + 1
			if prior < 0 {
				first = reusable
			}
			for flushed := range 2 {
				for bufCap := 2; bufCap <= 5; bufCap++ {
					for widthsCap := 1; widthsCap <= 4; widthsCap++ {
						fmt.Fprintf(&input, "%d %d %d %d %d %d\n", flushed, prior, reusable, first, bufCap, widthsCap)
						slot, reused := max(0, reusable), reusable >= 0
						if flushed == 0 && prior > slot {
							slot, reused = prior, false
						}
						want = append(want, fmt.Sprintf("%d %t|0 %d 0 0 0 false 0 1 %d %t 0 %d",
							slot, reused, bufCap, max(0, first), first >= 0, widthsCap))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-tabwriter-line-state", len(want), &input) {
		if got != want[i] {
			log.Fatalf("case %d: Lean returned %q, want %q", i, got, want[i])
		}
	}
	const fixture = "difftest/text/tabwriter/line-state/testdata/line_state_test.go"
	if err := check.TestInPackage("text/tabwriter", "TestGoLeanLineState", fixture); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Go and Lean matched addLine and reset on all %d bounded profiles\n", len(want))
}
