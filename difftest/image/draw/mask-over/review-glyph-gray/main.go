package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/image/draw/mask-over/review-glyph-gray/testdata/glyph_gray_test.go"
	if err := check.TestInPackage("image/draw", "TestGoLeanReviewGlyphGray", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 2 2 1 1 0 0 1 1 3 2 4 42 0 128 32768 0 0 32768\n" +
		"1 2 2 1 1 0 0 1 1 3 2 4 42 0 128 32768 0 0 32768\n")
	wants := []string{
		"7002060510617464838 [255,96,179,174,134,61,81,195;74,154,138,216,66,73,9,186]",
		"16463300949655835069 [242,179,234,201,165,159,173,215;57,153,142,229,60,108,65,209]",
	}
	for i, got := range check.LeanRows("godiff-image-draw-mask-over", len(wants), input) {
		if got != wants[i] {
			log.Fatalf("mask row %d: got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go and Lean passed multirow glyph and gray mask reviewer controls")
}
