package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/image/draw/convert/review-cmyk-gray/testdata/convert_test.go"
	if err := check.TestInPackage("image/draw", "TestGoLeanReviewCMYKGray", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("2 2 2 1 1 1 1 3 5 42 1 45 0 0 0\n" +
		"3 2 2 1 1 1 1 3 5 42 1 255 0 0 128\n")
	wants := []string{
		"2982639315406742400 [45,45,45,255,45,45,45,255;45,45,45,255,45,45,45,255]",
		"11113270738230072803 [0,127,127,255,0,127,127,255;0,127,127,255,0,127,127,255]",
	}
	for i, got := range check.LeanRows("godiff-image-draw-convert", len(wants), input) {
		if got != wants[i] {
			log.Fatalf("conversion row %d: got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go and Lean passed multirow gray and CMYK reviewer controls")
}
