package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/image/draw/composite/review-mask/testdata/mask_review_test.go"
	if err := check.TestInPackage("image/draw", "TestGoLeanReviewMaskedComposite", fixture); err != nil {
		log.Fatal(err)
	}
	var rows strings.Builder
	for _, c := range []struct {
		mode int
		rest string
	}{
		{1, "0 0 3 2 0 0 1 1 1 1 0 0 42 32768"},
		{3, "1 1 2 2 0 0 1 1 0 1 1 1 42 32768"},
		{3, "0 0 3 2 0 0 0 0 1 0 0 1 42 0"},
		{3, "0 0 3 2 0 0 0 0 0 0 0 1 42 0"},
	} {
		fmt.Fprintf(&rows, "%d %d %s\n", c.mode, strconv.IntSize, c.rest)
	}
	wants := []string{
		"5942215758983369136 9569,9564,9556,54311",
		"16269126436090122495 47031,46260,44975,47031",
		"13902801993549345298 27242,27242,26985,61937",
		"14867547793040540355 17733,17733,17733,52428",
	}
	for i, got := range check.LeanRows("godiff-image-draw-composite", len(wants), strings.NewReader(rows.String())) {
		if got != wants[i] {
			log.Fatalf("composite row %d: got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go passed 18 exact multirow composite profiles and Lean passed four reviewer witnesses")
}
