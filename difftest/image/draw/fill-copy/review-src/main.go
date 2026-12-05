package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/image/draw/fill-copy/review-src/testdata/src_test.go"
	if err := check.TestInPackage("image/draw", "TestGoLeanReviewFillCopySrc", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("2 2 2 0 1 0 0 0 1 2 2 42 0 0 0 0\n" +
		"1 2 2 1 1 0 0 0 4 3 3 42 255 256 32768 65535\n")
	wants := []string{
		"2253431067870035257 [84,155;246,71]",
		"3293630963257108088 [0,1,128,255,0,1,128,255;0,1,128,255,0,1,128,255]",
	}
	for i, got := range check.LeanRows("godiff-image-draw-fill-copy", len(wants), input) {
		if got != wants[i] {
			log.Fatalf("fill/copy row %d: got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go and Lean passed the overlapping copy and multirow fill reviewer controls")
}
