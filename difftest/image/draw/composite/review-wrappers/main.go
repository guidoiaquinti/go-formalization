package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	dstColor := color.RGBA64{R: 40000, A: 65535}
	srcColor := color.RGBA64{R: 2000, A: 32768}
	const overRed = 21999
	for _, method := range []bool{false, true} {
		for _, op := range []draw.Op{draw.Src, draw.Over} {
			r := image.Rect(0, 0, 2, 1)
			dst := image.NewRGBA64(r)
			dst.SetRGBA64(0, 0, dstColor)
			dst.SetRGBA64(1, 0, dstColor)
			src := image.NewRGBA64(image.Rect(0, 0, 1, 1))
			src.SetRGBA64(0, 0, srcColor)
			if method {
				op.Draw(dst, r, src, image.Point{})
			} else {
				draw.Draw(dst, r, src, image.Point{}, op)
			}
			want := srcColor
			if op == draw.Over {
				want = color.RGBA64{R: overRed, A: 65535}
			}
			if got, untouched := dst.RGBA64At(0, 0), dst.RGBA64At(1, 0); got != want || untouched != dstColor {
				log.Fatalf("method=%t op=%v: got %v and %v, want %v and %v", method, op, got, untouched, want, dstColor)
			}
		}
	}
	var rows strings.Builder
	for _, mode := range []int{0, 2} {
		fmt.Fprintf(&rows, "%d %d 0 0 3 2 0 0 0 0 1 0 0 0 42 0\n", mode, strconv.IntSize)
	}
	for i, got := range check.LeanRows("godiff-image-draw-composite", 2, strings.NewReader(rows.String())) {
		const want = "2705734570891342890 18063,18058,18048,61759"
		if got != want {
			log.Fatalf("composite wrapper row %d: got %q, want %q", i, got, want)
		}
	}
	fmt.Println("Go passed four exact wrapper witnesses and Lean passed two Over mutation witnesses")
}
