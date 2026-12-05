package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("image/draw", "TestGoLeanReviewPalette", "difftest/image/draw/palette/review/testdata/palette_review_test.go"); err != nil {
		log.Fatal(err)
	}
	const rows = "0 64 0 0 5 4 0 0 1 0 0 0\n1 64 -1 0 5 4 0 0 1 0 0 0\n"
	want := []string{"00000001011000000101", "00000010110000001011"}
	for i, got := range check.LeanRows("godiff-image-draw-palette", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("palette control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Native palette witnesses and two Lean mutation controls passed")
}
