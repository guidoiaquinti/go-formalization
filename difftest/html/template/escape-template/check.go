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
	for changed := range 2 {
		for _, output := range []int{0, 10, 27} {
			for kind := range 3 {
				fmt.Fprintln(&input, changed, output, kind)
				if changed == 0 {
					want = append(want, fmt.Sprintf("%d %s", output, []string{"-", "-", "old"}[kind]))
				} else {
					want = append(want, []string{"nil-map", fmt.Sprintf("%d callee$htmltemplate_stateJS", output), "shared"}[kind])
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-escape-template", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscapeTemplate",
		"difftest/html/template/escape-template/testdata/template_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d escapeTemplate cases passed\n", len(want))
}
