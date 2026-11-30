package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	type block struct{ start, count int }
	var blocks []block
	for start := 0; start <= unicode.MaxRune; start += 1024 {
		blocks = append(blocks, block{start, min(1024, unicode.MaxRune+1-start)})
	}
	for _, r := range []int{-1 << 31, -1, unicode.MaxRune + 1, 1<<31 - 1} {
		blocks = append(blocks, block{r, 1})
	}
	var wire bytes.Buffer
	for _, b := range blocks {
		fmt.Fprintln(&wire, b.start, b.count)
	}
	for i, got := range check.LeanRows("godiff-json-v2-is-letter-or-digit", len(blocks), &wire) {
		b := blocks[i]
		var want strings.Builder
		for j := range b.count {
			r := rune(b.start + j)
			if r == '_' || unicode.Is(unicode.Letter, r) || unicode.Is(unicode.Number, r) {
				want.WriteByte('1')
			} else {
				want.WriteByte('0')
			}
		}
		if got != want.String() {
			log.Fatalf("block starting at %#x: Lean classification differs from pinned Unicode", b.start)
		}
	}
	if err := check.TestInPackage("encoding/json/v2", "TestGoLeanIsLetterOrDigit",
		"difftest/encoding/json/v2/is-letter-or-digit/testdata/fields_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d isLetterOrDigit cases passed\n", unicode.MaxRune+5)
}
