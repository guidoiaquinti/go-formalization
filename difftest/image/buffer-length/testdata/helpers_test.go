package image

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"testing"
)

func goLeanPixelLength(bytesPerPixel int, r Rectangle) (out string) {
	defer func() {
		if raised := recover(); raised != nil {
			if raised == "image: NewFixture Rectangle has huge or negative dimensions" {
				out = "panic"
				return
			}
			panic(raised)
		}
	}()
	return strconv.Itoa(pixelBufferLength(bytesPerPixel, r, "Fixture"))
}

func TestGoLeanBufferLength(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_IMAGE_BUFFER_LENGTH_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	cases := 0
	for {
		var x, y, z, x0, y0, x1, y1, wantAdd, wantMul int
		var wantPixel string
		n, err := fmt.Fscan(input, &x, &y, &z, &x0, &y0, &x1, &y1, &wantAdd, &wantMul, &wantPixel)
		if n == 0 && err != nil {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		cases++
		r := Rectangle{Point{x0, y0}, Point{x1, y1}}
		gotAdd, gotMul := add2NonNeg(x, y), mul3NonNeg(x, y, z)
		gotPixel := goLeanPixelLength(x, r)
		if gotAdd != wantAdd || gotMul != wantMul || gotPixel != wantPixel {
			t.Fatalf("case %d (%d %d %d, %v): Go got %d %d %s, want %d %d %s", cases, x, y, z, r, gotAdd, gotMul, gotPixel, wantAdd, wantMul, wantPixel)
		}
	}
	if cases != 50913 {
		t.Fatalf("read %d cases, want 50913", cases)
	}
}
