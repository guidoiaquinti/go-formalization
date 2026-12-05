package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
)

func main() {
	palette := make(color.Palette, 257)
	for i := range palette {
		palette[i] = color.RGBA64{R: uint16(i), A: 65535}
	}
	img := image.NewPaletted(image.Rect(0, 0, 1, 1), palette)
	if index := img.ColorIndexAt(0, 0); index != 0 {
		panic(fmt.Sprintf("unexpected initial pixel index %d", index))
	}
	defer func() {
		if failure := recover(); failure != nil {
			fmt.Printf("Opaque panicked on a one-pixel image with an opaque entry at index zero: %v\n", failure)
			os.Exit(1)
		}
	}()
	opaque := img.Opaque()
	fmt.Printf("Opaque returned %t; expected true\n", opaque)
	if !opaque {
		os.Exit(1)
	}
}
