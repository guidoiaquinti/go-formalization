package main

import (
	"fmt"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("go/token", "TestGoLeanTreeCheck", "difftest/go/token/tree-check/testdata/check_test.go"); err != nil {
		panic(err)
	}
	var input strings.Builder
	var wants []string
	for l := -1; l <= 3; l++ {
		for r := -1; r <= 3; r++ {
			fmt.Fprintf(&input, "0 %d %d 0 0\n", l, r)
			wants = append(wants, "ok")
			for h := -1; h <= 5; h++ {
				for b := -5; b <= 5; b++ {
					fmt.Fprintf(&input, "1 %d %d %d %d\n", l, r, h, b)
					want := "ok"
					switch {
					case b != r-l:
						want = "bad node.balance"
					case b < -2 || b > 2:
						want = fmt.Sprintf("node.balance out of range: %d", b)
					case h != 1+max(l, r):
						want = "bad node.height"
					}
					wants = append(wants, want)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-tree-check", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			panic(fmt.Sprintf("row %d: Lean returned %q, want %q", i, got, wants[i]))
		}
	}
	fmt.Printf("%d deterministic node check profiles agreed\n", len(wants))
}
