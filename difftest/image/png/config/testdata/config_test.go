package png

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPNGConfig(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_PNG_CONFIG_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Stage, CB, Depth, Signature int
		Data                        []byte
		Want                        string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	status := func(err error) string {
		switch err {
		case nil:
			return "ok"
		case io.EOF:
			return "EOF"
		case io.ErrUnexpectedEOF:
			return "short"
		case chunkOrderError:
			return "order"
		case FormatError("bad IHDR length"), FormatError("bad PLTE length"), FormatError("bad tRNS length"), FormatError("bad IEND length"):
			return "length"
		case FormatError("PLTE, color type mismatch"), FormatError("tRNS, color type mismatch"):
			return "type"
		case FormatError("invalid checksum"):
			return "checksum"
		case FormatError("not a PNG file"):
			return "signature"
		case FormatError("non-positive dimension"):
			return "dimension"
		case FormatError("invalid interlace method"):
			return "interlace"
		}
		if strings.Contains(err.Error(), "Bad chunk length:") {
			return "oversize"
		}
		return err.Error()
	}
	paletteText := func(p color.Palette) string {
		var fields []string
		add := func(r, g, b, a byte) {
			for _, value := range []byte{r, g, b, a} {
				fields = append(fields, strconv.Itoa(int(value)))
			}
		}
		for _, c := range p {
			switch c := c.(type) {
			case color.RGBA:
				add(c.R, c.G, c.B, c.A)
			case color.NRGBA:
				add(c.R, c.G, c.B, c.A)
			default:
				t.Fatal("unexpected palette color")
			}
		}
		return strings.Join(fields, ",")
	}
	for i, tc := range cases {
		source := bytes.NewReader(tc.Data)
		d := decoder{r: source, crc: crc32.NewIEEE(), stage: tc.Stage, cb: tc.CB, depth: tc.Depth}
		d.palette = make(color.Palette, 256)
		for j := range d.palette {
			d.palette[j] = color.RGBA{A: 255}
		}
		d.palette[0], d.palette[1] = color.RGBA{1, 2, 3, 255}, color.RGBA{4, 5, 6, 255}
		d.palette = d.palette[:2]
		err := d.parseChunk(true)
		parsed := fmt.Sprintf("%s:%d:%d:%d:%s", status(err), len(tc.Data)-source.Len(), d.stage, d.cb, paletteText(d.palette))
		stream := append([]byte(pngHeader), tc.Data...)
		if tc.Signature == 0 {
			stream[0] = 0
		}
		source.Reset(stream)
		cfg, err := DecodeConfig(source)
		label, description := status(err), "-"
		if err == nil {
			p, isPalette := cfg.ColorModel.(color.Palette)
			if isPalette {
				label = "palette"
			} else {
				label = map[color.Model]string{color.GrayModel: "gray", color.Gray16Model: "gray16", color.RGBAModel: "rgba",
					color.RGBA64Model: "rgba64", color.NRGBAModel: "nrgba", color.NRGBA64Model: "nrgba64"}[cfg.ColorModel]
			}
			description = fmt.Sprintf("%d:%d:%s", cfg.Width, cfg.Height, paletteText(p))
		}
		_, format, _ := image.DecodeConfig(bytes.NewReader(stream))
		got := fmt.Sprintf("%s|%s:%d:%s|%t", parsed, label, len(stream)-source.Len(), description, format == "png")
		if got != tc.Want {
			t.Fatalf("case %d %+v: got %q; want %q", i, tc, got, tc.Want)
		}
	}
}
