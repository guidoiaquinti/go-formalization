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
	for _, initial := range []int{0, 10, 30} {
		var visit func([]int)
		visit = func(nodes []int) {
			fmt.Fprint(&input, initial)
			for _, node := range nodes {
				fmt.Fprint(&input, " ", node)
			}
			fmt.Fprintln(&input)
			state, jump := initial, 0
			for _, node := range nodes {
				if node != 0 {
					state, jump = 30, node
					break
				}
				if initial == 30 {
					break
				}
			}
			want = append(want, fmt.Sprintf("%d %d", state, jump))
			if len(nodes) < 6 {
				for node := range 3 {
					visit(append(nodes, node))
				}
			}
		}
		visit(nil)
	}
	for i, got := range check.LeanRows("godiff-html-template-escape-list", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscapeList",
		"difftest/html/template/escape-list/testdata/list_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d list cases passed in Go and Lean, plus 3 nil lists in Go\n", len(want))
}
