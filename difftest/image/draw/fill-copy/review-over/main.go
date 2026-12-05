package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/image/draw/fill-copy/review-over/testdata/over_test.go"
	if err := check.TestInPackage("image/draw", "TestGoLeanReviewFillCopyOver", fixture); err != nil {
		log.Fatal(err)
	}
	const rows = "0 1 2 1 1 0 0 0 4 3 3 42 32768 0 0 32768\n3 2 1 1 0 0 0 0 4 0 0 42 0 0 0 0\n"
	want := []string{
		"4103268080378261668 [255,64,119,201;134,103,92,229]",
		"16226633678241039472 [120,188,61,253,137,128,150,249]",
	}
	for i, got := range check.LeanRows("godiff-image-draw-fill-copy", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("over control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed strided Over fill and overlapping Over copy controls")
}
