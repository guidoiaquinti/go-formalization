package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/image/draw/convert/review-nrgba/testdata/nrgba_review_test.go"
	if err := check.TestInPackage("image/draw", "TestGoLeanReviewNRGBAConversion", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 2 2 1 1 1 1 3 5 42 1 200 100 50 128\n" +
		"1 2 2 1 1 1 1 3 5 42 1 200 100 50 128\n")
	wants := []string{
		"194229614500253522 [227,114,144,201,147,91,79,215;107,153,117,229,102,99,31,209]",
		"11503223099851535667 [100,50,25,128,100,50,25,128;100,50,25,128,100,50,25,128]",
	}
	for i, got := range check.LeanRows("godiff-image-draw-convert", len(wants), input) {
		if got != wants[i] {
			log.Fatalf("NRGBA conversion row %d: got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go and Lean passed multirow NRGBA Over and Src reviewer controls")
}
