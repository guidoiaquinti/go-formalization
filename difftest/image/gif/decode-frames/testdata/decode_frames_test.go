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

func TestGoLeanGIFDecodeFrames(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_GIF_DECODE_FRAMES_CASES"))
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
	status := func(err error) string {
		if err == nil {
			return "ok"
		}
		msg := err.Error()
		switch {
		case err == errNotEnough:
			return "not enough"
		case err == errTooMuch:
			return "extra"
		case err == errBadPixel:
			return "pixel"
		case strings.HasPrefix(msg, "gif: reading header:"):
			return "header"
		case strings.HasPrefix(msg, "gif: reading color table:"):
			return "palette"
		case strings.HasPrefix(msg, "gif: can't read image descriptor:"):
			return "short"
		case strings.HasPrefix(msg, "gif: pixel size in decode out of range"):
			return "width"
		case strings.HasPrefix(msg, "gif: reading image data:"):
			return "data"
		case strings.HasPrefix(msg, "gif: reading extension:"):
			return "extension"
		case strings.HasPrefix(msg, "gif: reading frames:"):
			return "frames"
		case strings.HasPrefix(msg, "gif: unknown block type:"):
			return "unknown"
		case msg == "gif: missing image data":
			return "missing"
		case msg == "gif: frame bounds larger than image bounds":
			return "bounds"
		case msg == "gif: no color table":
			return "no palette"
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
	rgb := func(p color.Palette, withAlpha bool) string {
		var data []byte
		for _, c := range p {
			r := c.(color.RGBA)
			data = append(data, r.R, r.G, r.B)
			if withAlpha {
				data = append(data, r.A)
			}
		}
		return render(data)
	}
	frame := func(f *image.Paletted) string {
		b := f.Bounds()
		return fmt.Sprintf("%d:%d:%d:%d:%s:%s", b.Min.X, b.Min.Y, b.Dx(), b.Dy(), render(f.Pix), rgb(f.Palette, true))
	}
	for i, tc := range cases {
		first, err := Decode(bytes.NewReader(tc.Data))
		all, allErr := DecodeAll(bytes.NewReader(tc.Data))
		var d decoder
		if got := status(d.decode(bytes.NewReader(tc.Data), false, true)); got != status(allErr) {
			t.Fatalf("case %d: direct decoder mismatch", i)
		}
		firstText, allText := "-", "-"
		if err == nil {
			firstText = frame(first.(*image.Paletted))
		}
		if allErr == nil {
			frames := make([]string, len(all.Image))
			for j, f := range all.Image {
				frames[j] = fmt.Sprintf("%s:%d:%d", frame(f), all.Delay[j], all.Disposal[j])
			}
			p := all.Config.ColorModel.(color.Palette)
			allText = fmt.Sprintf("%d:%d:%d:%d:%s|%s", all.Config.Width, all.Config.Height, all.BackgroundIndex, all.LoopCount, rgb(p, false), strings.Join(frames, "/"))
		}
		got := fmt.Sprintf("%s|%s|%s|%s", status(err), firstText, status(allErr), allText)
		if got != tc.Want {
			t.Fatalf("case %d input %x: got %q; want %q", i, tc.Data, got, tc.Want)
		}
	}
}
