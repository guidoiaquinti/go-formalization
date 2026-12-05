package gif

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

func TestGoLeanGIFScreen(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_GIF_SCREEN_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Fields byte
		Data   []byte
		Want   string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	status := func(err error) string {
		if err == nil {
			return "ok"
		}
		msg := err.Error()
		switch {
		case strings.HasPrefix(msg, "gif: reading header:"):
			return "header"
		case strings.HasPrefix(msg, "gif: reading color table:"):
			return "palette"
		case strings.HasPrefix(msg, "gif: can't recognize format"):
			return "version"
		case err == image.ErrFormat:
			return "unknown"
		default:
			return msg
		}
	}
	render := func(raw []byte) string {
		parts := make([]string, len(raw))
		for i, b := range raw {
			parts[i] = strconv.Itoa(int(b))
		}
		return strings.Join(parts, ",")
	}
	rgb := func(p color.Palette) string {
		var data []byte
		for _, c := range p {
			r, ok := c.(color.RGBA)
			if !ok || r.A != 255 {
				t.Fatal("unexpected GIF palette color")
			}
			data = append(data, r.R, r.G, r.B)
		}
		return render(data)
	}
	for i, tc := range cases {
		input := bytes.NewReader(tc.Data)
		d := decoder{r: input}
		err := d.readHeaderAndScreenDescriptor()
		offset := input.Len()
		cfg, cfgErr := DecodeConfig(bytes.NewReader(tc.Data))
		p, _ := cfg.ColorModel.(color.Palette)
		registered, format, registerErr := image.DecodeConfig(bytes.NewReader(tc.Data))
		if registerErr != image.ErrFormat && (format != "gif" || registered.Width != cfg.Width || registered.Height != cfg.Height || status(registerErr) != status(cfgErr)) {
			t.Fatalf("case %d: registered config mismatch", i)
		}
		input.Reset(tc.Data[min(13, len(tc.Data)):])
		palette, paletteErr := d.readColorTable(tc.Fields)
		got := fmt.Sprintf("%s|%s|%d|%d|%d|%s|%d|%s|%d|%d|%s|%s|%s|%s|%d",
			status(err), render([]byte(d.vers)), d.width, d.height, d.backgroundIndex, rgb(d.globalColorTable), offset,
			status(cfgErr), cfg.Width, cfg.Height, rgb(p), status(registerErr), status(paletteErr), rgb(palette), input.Len())
		if got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
}
