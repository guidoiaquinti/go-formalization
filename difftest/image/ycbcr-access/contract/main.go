package main

import (
	"fmt"
	"image"
	"os"
)

func main() {
	r := image.Rect(-1, 0, 0, 1)
	img := image.NewYCbCr(r, image.YCbCrSubsampleRatio422)
	fmt.Printf("bounds=%v chroma offset=%d Cb length=%d Cr length=%d\n", img.Bounds(), img.COffset(-1, 0), len(img.Cb), len(img.Cr))
	defer func() {
		if failure := recover(); failure != nil {
			fmt.Printf("reading an in-bounds pixel panicked: %v\n", failure)
			os.Exit(1)
		}
	}()
	fmt.Printf("pixel=%v\n", img.YCbCrAt(-1, 0))
}
