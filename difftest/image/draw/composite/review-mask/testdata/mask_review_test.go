package draw

import (
	"image"
	"image/color"
	"testing"
)

type maskReviewSource struct{ image.Image }

func TestGoLeanReviewMaskedComposite(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	covered := image.Rect(0, 0, 2, 2)
	src := image.NewRGBA64(covered)
	mask := image.NewAlpha16(image.Rect(3, 4, 5, 6))
	alpha := []uint16{0, 32768, 65535, 32768}
	old := color.RGBA64{R: 16448, A: 65535}
	for i, a := range alpha {
		x, y := i%2, i/2
		src.SetRGBA64(x, y, color.RGBA64{R: 32896, A: 65535})
		mask.SetAlpha16(x+3, y+4, color.Alpha16{A: a})
	}
	for _, public := range []bool{false, true} {
		for _, generic := range []bool{false, true} {
			for _, masked := range []bool{false, true} {
				for _, op := range []Op{Src, Over} {
					var dst Image = image.NewRGBA64(bounds)
					if !public {
						dst = image.NewRGBA(bounds)
					}
					for y := 0; y < 2; y++ {
						for x := 0; x < 3; x++ {
							dst.Set(x, y, old)
						}
					}
					var source image.Image = src
					var coverage image.Image
					if masked {
						coverage = mask
					}
					if generic {
						source = maskReviewSource{source}
						if coverage != nil {
							coverage = maskReviewSource{coverage}
						}
					}
					if public {
						DrawMask(dst, bounds, source, image.Point{}, coverage, image.Pt(3, 4), op)
					} else {
						drawRGBA(dst.(*image.RGBA), covered, source, image.Point{}, coverage, image.Pt(3, 4), op)
					}
					for i, a := range alpha {
						if !masked {
							a = 65535
						}
						want := color.RGBA64{R: 32896, A: 65535}
						switch a {
						case 0:
							want = color.RGBA64{}
							if op == Over {
								want = old
							}
						case 32768:
							want = color.RGBA64{R: 16448, A: 32768}
							if op == Over {
								want = color.RGBA64{R: 24672, A: 65535}
							}
						}
						if !public {
							want.A = (want.A >> 8) * 257
						}
						x, y := i%2, i/2
						got := dst.(image.RGBA64Image).RGBA64At(x, y)
						if got != want {
							t.Fatalf("public=%t generic=%t masked=%t op=%v pixel (%d,%d) = %v, want %v", public, generic, masked, op, x, y, got, want)
						}
						if got := dst.(image.RGBA64Image).RGBA64At(2, y); got != old {
							t.Fatalf("outside pixel at (2,%d) = %v, want %v", y, got, old)
						}
					}
				}
			}
		}
	}

	for _, public := range []bool{false, true} {
		dst := image.NewRGBA(image.Rect(0, 0, 2, 3))
		for y, red := range []uint8{15, 105, 201} {
			dst.SetRGBA(0, y, color.RGBA{R: red, A: 255})
		}
		mask := image.NewAlpha16(image.Rect(2, 2, 3, 4))
		mask.SetAlpha16(2, 2, color.Alpha16{A: 65535})
		mask.SetAlpha16(2, 3, color.Alpha16{A: 65535})
		r := image.Rect(0, 1, 1, 3)
		if public {
			DrawMask(dst, r, dst, image.Point{}, mask, image.Pt(2, 2), Src)
		} else {
			drawRGBA(dst, r, dst, image.Point{}, mask, image.Pt(2, 2), Src)
		}
		for y, want := range []uint8{15, 15, 105} {
			if got := dst.RGBAAt(0, y).R; got != want {
				t.Fatalf("public=%t overlapping row %d = %d, want %d", public, y, got, want)
			}
		}
	}
}
