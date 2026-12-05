package main

import (
	"fmt"
	"image"
	"math"
	"os"
)

func main() {
	// The horizontal dimension collapses. Its original midpoint is
	// representable, even though summing the endpoints overflows.
	r := image.Rect(math.MaxInt-2, 0, math.MaxInt, 4)
	got := r.Inset(2)
	want := image.Rect(math.MaxInt-1, 2, math.MaxInt-1, 2)
	if got != want {
		fmt.Printf("%v.Inset(2) = %v; want %v\n", r, got, want)
	}
	s := image.Rect(0, 0, 1, 1)
	inset := s.Inset(math.MaxInt)
	ordered := inset.Min.X <= inset.Max.X && inset.Min.Y <= inset.Max.Y
	if !ordered {
		fmt.Printf("%v.Inset(MaxInt) = %v; want ordered endpoints\n", s, inset)
	}
	if got != want || !ordered {
		os.Exit(1)
	}
}
