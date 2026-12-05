package draw

import (
	"fmt"
	"image"
	"os"
	"strconv"
	"strings"
	"testing"
)

type helperReviewImage struct {
	image.Image
	uncomparable []int
}

func reviewBackward(dst, src image.Image, r image.Rectangle, sp image.Point) (result string) {
	defer func() {
		if panicValue := recover(); panicValue != nil {
			if strings.Contains(fmt.Sprint(panicValue), "comparing uncomparable type") {
				result = "incomparable"
			} else {
				result = fmt.Sprint(panicValue)
			}
		}
	}()
	return strconv.FormatBool(processBackward(dst, r, src, sp))
}

func TestGoLeanReviewDrawGeometry(t *testing.T) {
	var rows strings.Builder
	for _, c := range []struct{ input, want int32 }{
		{-2147483648, 0}, {-1, 0}, {0, 0}, {42, 42},
		{65535, 65535}, {65536, 65535}, {2147483647, 65535},
	} {
		if got := clamp(c.input); got != c.want {
			t.Fatalf("clamp(%d) = %d, want %d", c.input, got, c.want)
		}
		fmt.Fprintf(&rows, "0 %d|%d\n", c.input, c.want)
	}
	r := image.Rect(4, 4, 8, 8)
	a, b := image.NewRGBA(r), image.NewRGBA(r)
	n := helperReviewImage{Image: a}
	for _, c := range []struct {
		mode     int
		dst, src image.Image
		sp       image.Point
		want     string
	}{
		{1, a, a, image.Pt(3, 4), "true"},
		{1, a, a, image.Pt(5, 3), "true"},
		{1, a, a, image.Pt(3, 5), "false"},
		{1, a, a, image.Pt(0, 4), "false"},
		{0, a, b, image.Pt(3, 4), "false"},
		{2, n, n, image.Pt(3, 4), "incomparable"},
	} {
		if got := reviewBackward(c.dst, c.src, r, c.sp); got != c.want {
			t.Fatalf("processBackward mode %d origin %v: got %q, want %q", c.mode, c.sp, got, c.want)
		}
		fmt.Fprintf(&rows, "2 %d %d 4 4 8 8 %d %d|%s\n", strconv.IntSize, c.mode, c.sp.X, c.sp.Y, c.want)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REVIEW_DRAW_GEOMETRY"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
