package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const bridge = "difftest/math/big/byte-reader/review/testdata/reader_test.go"
	if err := check.TestInPackage("math/big", "TestGoLeanReviewByteReader", bridge); err != nil {
		log.Fatal(err)
	}
	const input = "8364 3 0 0\n8364 3 2 2\n8232 3 0 0\n128512 1 0 1\n"
	want := []string{"172|invalid rune U+20AC '€'|", "172|scanner error|scanner error", "40|invalid rune U+2028|", "0||EOF"}
	faults := [][4]string{
		{"0|invalid rune U+20AC '€'|", "0|scanner error|scanner error", "0|invalid rune U+2028|", "0||EOF"},
		{"172|invalid rune U+20AC '€'|", "172|invalid rune U+20AC '€'|scanner error", "40|invalid rune U+2028|", "0||EOF"},
		{"172|invalid rune U+20AC '€'|", "172|scanner error|scanner error", "40|invalid rune U+2028 '\u2028'|", "0||EOF"},
		{"172|invalid rune U+20AC '€'|", "172|scanner error|", "40|invalid rune U+2028|", "0||"},
	}
	counts := [4]int{}
	for i, got := range check.LeanRows("godiff-math-big-byte-reader", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
		for j := range faults {
			if faults[j][i] != want[i] {
				counts[j]++
			}
		}
	}
	if counts != [4]int{3, 1, 1, 2} {
		log.Fatalf("unexpected mutation counts %v", counts)
	}
	fmt.Printf("4 literal adapter outcomes, failure counts %v for zero byte, diagnostic precedence, all printable and dropped unread error\n", counts)
}
