package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"reflect"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func sameError(a, b error) bool {
	return reflect.TypeOf(a) == reflect.TypeOf(b) && fmt.Sprint(a) == fmt.Sprint(b)
}

func checkDispatch(data []byte, lean string) {
	config, configName, configErr := image.DecodeConfig(bytes.NewReader(data))
	pixels, name, err := image.Decode(bytes.NewReader(data))
	want := "unknown"
	if len(data) >= 2 && data[0] == 255 && data[1] == 216 {
		want = "1:true:true"
		directConfig, directConfigErr := jpeg.DecodeConfig(bytes.NewReader(data))
		directPixels, directErr := jpeg.Decode(bytes.NewReader(data))
		if name != "jpeg" || configName != "jpeg" || !sameError(err, directErr) ||
			!sameError(configErr, directConfigErr) || !reflect.DeepEqual(config, directConfig) ||
			!reflect.DeepEqual(pixels, directPixels) {
			log.Fatalf("registered callbacks differ from direct JPEG calls on %x", data)
		}
	} else if err != image.ErrFormat || configErr != image.ErrFormat || name != "" || configName != "" {
		log.Fatalf("non-JPEG prefix %x selected %q and %q with errors %v and %v", data, name, configName, err, configErr)
	}
	if lean != want {
		log.Fatalf("input %x: Lean %q, expected %q", data, lean, want)
	}
}

func main() {
	var input bytes.Buffer
	for a := range 256 {
		for b := range 256 {
			fmt.Fprintf(&input, "%d %d\n", a, b)
		}
	}
	for i, row := range check.LeanRows("godiff-jpeg-registration", 65536, &input) {
		checkDispatch([]byte{byte(i >> 8), byte(i)}, row)
	}
	// Include short prefixes and streams that reach the registered callbacks.
	cases := [][]byte{nil, {255}, {255, 216, 255, 217}}
	rgba := image.NewRGBA(image.Rect(0, 0, 2, 3))
	for y := range 3 {
		for x := range 2 {
			rgba.SetRGBA(x, y, color.RGBA{R: 80, G: 100, B: 120, A: 255})
		}
	}
	for _, source := range []image.Image{image.NewGray(image.Rect(0, 0, 1, 1)), rgba} {
		var encoded bytes.Buffer
		if err := jpeg.Encode(&encoded, source, nil); err != nil {
			log.Fatal(err)
		}
		cases = append(cases, encoded.Bytes())
	}
	input.Reset()
	for _, data := range cases {
		if len(data) == 0 {
			input.WriteString("-1")
		}
		for i, b := range data {
			if i > 0 {
				input.WriteByte(' ')
			}
			fmt.Fprint(&input, b)
		}
		input.WriteByte('\n')
	}
	for i, row := range check.LeanRows("godiff-jpeg-registration", len(cases), &input) {
		checkDispatch(cases[i], row)
	}
	fmt.Printf("Go and Lean matched JPEG registration on %d inputs\n", 65536+len(cases))
}
