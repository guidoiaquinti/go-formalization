package png

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPNGImagePass(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_PNG_IMAGE_PASS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		W, H, CB, Depth, Pass, Interlaced, Transparent int
		Data                                           []byte
		Want                                           string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	render := func(img image.Image, err error) string {
		switch err {
		case FormatError("not enough pixel data"):
			return "not enough"
		case FormatError("bad filter type"):
			return "filter"
		case nil:
		default:
			return err.Error()
		}
		if img == nil {
			return "none"
		}
		var pixels []byte
		var layout string
		var paletteSize int
		switch m := img.(type) {
		case *image.Gray:
			layout, pixels = "g", m.Pix
		case *image.Gray16:
			layout, pixels = "g16", m.Pix
		case *image.NRGBA:
			layout, pixels = "n", m.Pix
		case *image.NRGBA64:
			layout, pixels = "n16", m.Pix
		case *image.RGBA:
			layout, pixels = "r", m.Pix
		case *image.RGBA64:
			layout, pixels = "r16", m.Pix
		case *image.Paletted:
			layout, pixels, paletteSize = "p", m.Pix, len(m.Palette)
		default:
			t.Fatalf("unexpected type %T", img)
		}
		fields := make([]string, len(pixels))
		for i, b := range pixels {
			fields[i] = strconv.Itoa(int(b))
		}
		return fmt.Sprintf("%s:%d:%d:%d:%s", layout, img.Bounds().Dx(), img.Bounds().Dy(), paletteSize, strings.Join(fields, ","))
	}
	palette := make(color.Palette, 256)
	for i := range palette {
		palette[i] = color.RGBA{A: 255}
	}
	for i, tc := range cases {
		d := decoder{width: tc.W, height: tc.H, cb: tc.CB, depth: tc.Depth, interlace: tc.Interlaced,
			useTransparent: tc.Transparent == 1, transparent: [6]byte{0, 1, 0, 2, 0, 3}}
		if cbPaletted(tc.CB) {
			d.palette = palette[:2]
		}
		source := bytes.NewReader(tc.Data)
		img, err := d.readImagePass(source, tc.Pass, false)
		allocated, allocateErr := d.readImagePass(source, tc.Pass, true)
		allocation := render(allocated, allocateErr)
		merged := "-"
		if img != nil && allocated != nil && tc.Interlaced == 1 {
			d.mergePassInto(allocated, img, tc.Pass)
			merged = render(allocated, nil)
		}
		got := fmt.Sprintf("%s|%d|%s|%s", render(img, err), source.Len(), allocation, merged)
		if got != tc.Want {
			t.Fatalf("case %d %+v: got %q; want %q", i, tc, got, tc.Want)
		}
	}
}
