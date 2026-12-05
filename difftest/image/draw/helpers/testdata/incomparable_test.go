package draw_test

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"
)

type wrappedRGBA struct {
	*image.RGBA
	marker []byte
}

func TestDrawWithIncomparableImages(t *testing.T) {
	rect := image.Rect(0, 0, 1, 1)
	dst := wrappedRGBA{RGBA: image.NewRGBA(rect)}
	src := wrappedRGBA{RGBA: image.NewRGBA(rect)}
	paint := color.RGBA{R: 255, A: 255}
	src.SetRGBA(0, 0, paint)

	// A pointer to the same wrapper type is comparable. It establishes the
	// expected result for independently writable source and destination images.
	draw.Draw(&dst, rect, &src, rect.Min, draw.Src)
	if got := dst.RGBAAt(0, 0); got != paint {
		t.Fatalf("control copied %v, want %v", got, paint)
	}
	dst.SetRGBA(0, 0, color.RGBA{})
	defer func() {
		p := recover()
		if p == nil || !strings.Contains(fmt.Sprint(p), "comparing uncomparable type") {
			t.Fatalf("pinned disagreement changed: panic %v, resulting pixel %v", p, dst.RGBAAt(0, 0))
		}
	}()
	draw.Draw(dst, rect, src, rect.Min, draw.Src)
}
