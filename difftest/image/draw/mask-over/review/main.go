package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("image/draw", "TestGoLeanReviewMaskedOver", "difftest/image/draw/mask-over/review/testdata/review_mask_test.go"); err != nil {
		log.Fatal(err)
	}
	const rows = "2 2 1 1 0 0 0 0 0 0 0 0 0 1 255 0 0 0 0\n3 1 1 0 0 0 0 0 0 0 0 0 0 0 128 0 0 0 0\n"
	want := []string{
		"5162912902229175037 [40,126,13,211,87,126,124,173]",
		"1624103436406144202 [73,106,245,161]",
	}
	for i, got := range check.LeanRows("godiff-image-draw-mask-over", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("masked Over control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed overlap and partial-mask Over reviewer controls")
}
