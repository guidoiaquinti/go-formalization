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

type frameSink struct{ bytes.Buffer }

func (*frameSink) Flush() error { return nil }

func TestGoLeanGIFEncodeFrames(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_GIF_ENCODE_FRAMES_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Mode, Left, Top, Width, Height, Seed, Transparency, Delay, Disposal int
		Want                                                                string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	render := func(err error, raw []byte) string {
		status := "ok"
		if err != nil {
			mapped := map[string]string{
				"gif: must provide at least one image":              "empty",
				"gif: mismatched image and delay lengths":           "delay",
				"gif: mismatched image and disposal lengths":        "disposal",
				"gif: cannot encode image block with empty palette": "empty palette",
				"gif: image block is too large to encode":           "large",
				"gif: image block is out of bounds":                 "bounds",
			}
			status = mapped[err.Error()]
			if status == "" {
				status = err.Error()
			}
		}
		fields := make([]string, len(raw))
		for j, b := range raw {
			fields[j] = strconv.Itoa(int(b))
		}
		return status + ":" + strings.Join(fields, ",")
	}
	for i, tc := range cases {
		palette := color.Palette{color.RGBA{10, 20, 30, 255}, color.RGBA{40, 50, 60, 255}}
		if tc.Transparency >= 0 {
			c := palette[tc.Transparency].(color.RGBA)
			c.A = 0
			palette[tc.Transparency] = c
		}
		if tc.Mode == 4 {
			palette = nil
		}
		stride := tc.Width
		if tc.Mode == 5 {
			stride += 2
		}
		frame := &image.Paletted{Pix: make([]byte, stride*tc.Height), Stride: stride,
			Rect: image.Rect(tc.Left, tc.Top, tc.Left+tc.Width, tc.Top+tc.Height), Palette: palette}
		for j := range frame.Pix {
			frame.Pix[j] = byte((j + tc.Seed) % 2)
		}
		g := GIF{Config: image.Config{Width: 8, Height: 8}, LoopCount: 2,
			Image: []*image.Paletted{frame}, Delay: []int{tc.Delay}, Disposal: []byte{byte(tc.Disposal)}}
		switch tc.Mode {
		case 1:
			g.Image = nil
			g.Delay = nil
			g.Disposal = []byte{}
		case 2:
			g.Delay = nil
		case 3:
			g.Disposal = []byte{}
		case 6:
			g.Image = append(g.Image, frame)
			g.Delay = append(g.Delay, tc.Delay)
			g.Disposal = append(g.Disposal, byte(tc.Disposal))
		}
		var out frameSink
		err := EncodeAll(&out, &g)
		all := render(err, out.Bytes())
		out.Reset()
		err = Encode(&out, frame, nil)
		single := render(err, out.Bytes())
		out.Reset()
		e := encoder{w: &out, g: GIF{Config: image.Config{Width: 8, Height: 8}}}
		e.writeImageBlock(frame, tc.Delay, byte(tc.Disposal))
		block := render(e.err, out.Bytes())
		got := fmt.Sprintf("%s|%s|%s", all, single, block)
		if got != tc.Want {
			t.Fatalf("case %d %+v: got %q; want %q", i, tc, got, tc.Want)
		}
	}
}
