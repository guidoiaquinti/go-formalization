package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/image/draw/helpers/review-clip/testdata/clip_test.go"
	if err := check.TestInPackage("image/draw", "TestGoLeanReviewClip", fixture); err != nil {
		log.Fatal(err)
	}
	var rows strings.Builder
	for _, mode := range []int{0, 2} {
		fmt.Fprintf(&rows, "3 %d %d 2 3 8 9 3 4 8 9 10 20 13 24 9 19 30 40 32 42 29 38\n",
			strconv.IntSize, mode)
	}
	wants := []string{"3,4,6,8 10,20 -", "3,5,5,7 10,21 30,40"}
	for i, got := range check.LeanRows("godiff-image-draw-helpers", len(wants), strings.NewReader(rows.String())) {
		if got != wants[i] {
			log.Fatalf("clip row %d: got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go and Lean passed two clip mutation witnesses")
}
