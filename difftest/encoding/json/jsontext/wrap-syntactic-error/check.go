package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var want []string
	for mode, pointer := range []string{"/base", "", "/0", "/x"} {
		for cause := range 6 {
			for suffix := range 2 {
				for legacy := range 2 {
					for _, offset := range []int{0, 11} {
						fmt.Fprintln(&input, mode, cause, suffix, legacy, offset)
						if cause <= 1 && suffix == 0 {
							want = append(want, "direct")
							continue
						}
						ptr, context, adjust := pointer, 0, 1
						if suffix == 1 {
							ptr += "/a/b"
						}
						switch cause {
						case 2:
							adjust = 0
						case 4:
							adjust = 3
						case 5:
							context = mode
							if mode != 0 {
								adjust = 2
							}
							if mode >= 2 {
								ptr = ptr[:strings.LastIndexByte(ptr, '/')]
							}
						}
						want = append(want, fmt.Sprintf("%d %d|%s", offset+legacy*adjust, context, ptr))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-wrap-syntactic-error", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanWrapSyntacticError",
		"difftest/encoding/json/jsontext/wrap-syntactic-error/testdata/wrap_test.go"); err != nil {
		log.Fatal(err)
	}
}
