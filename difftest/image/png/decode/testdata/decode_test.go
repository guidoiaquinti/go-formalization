package png

import (
	"bytes"
	"compress/zlib"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPNGDecode(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_PNG_DECODE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data []byte
		Want string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	render := func(img image.Image, err error) string {
		switch err {
		case io.ErrUnexpectedEOF:
			return "short"
		case chunkOrderError:
			return "order"
		case FormatError("not enough pixel data"):
			return "not enough"
		case FormatError("too much pixel data"):
			return "too much"
		case FormatError("bad filter type"):
			return "filter"
		case FormatError("invalid checksum"):
			return "checksum"
		case FormatError(zlib.ErrChecksum.Error()):
			return "zlib checksum"
		case zlib.ErrHeader:
			return "zlib header"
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
		case *image.RGBA:
			layout, pixels = "r", m.Pix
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
	for i, tc := range cases {
		img, err := Decode(bytes.NewReader(tc.Data))
		if got := render(img, err); got != tc.Want {
			t.Fatalf("case %d stream %x: got %q; want %q", i, tc.Data, got, tc.Want)
		}
	}
}
