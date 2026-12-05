package gif

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanGIFFrameLayout(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_GIF_FRAME_LAYOUT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		ScreenWidth, ScreenHeight, Width, Height, Seed int
		Data                                           []byte
		Want                                           string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		input := bytes.NewReader(tc.Data)
		d := decoder{r: input, width: tc.ScreenWidth, height: tc.ScreenHeight, imageFields: 117}
		frame, err := d.newImageFromDescriptor()
		var result string
		switch {
		case err == nil:
			b := frame.Bounds()
			result = fmt.Sprintf("ok:%d:%d:%d:%d:%d", b.Min.X, b.Min.Y, b.Dx(), b.Dy(), len(frame.Pix))
			if frame.Stride != b.Dx() || frame.Palette != nil || !bytes.Equal(frame.Pix, make([]byte, len(frame.Pix))) {
				t.Fatalf("case %d: unexpected image initialization", i)
			}
		case strings.HasPrefix(err.Error(), "gif: can't read image descriptor:"):
			result = "short"
		case err.Error() == "gif: frame bounds larger than image bounds":
			result = "bounds"
		default:
			t.Fatal(err)
		}
		m := image.NewPaletted(image.Rect(3, 5, 3+tc.Width, 5+tc.Height), nil)
		for i := range m.Pix {
			m.Pix[i] = byte(i + tc.Seed)
		}
		uninterlace(m)
		pixels := make([]string, len(m.Pix))
		for i, b := range m.Pix {
			pixels[i] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%s|%d|%d|%s", result, d.imageFields, input.Len(), strings.Join(pixels, ","))
		if got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
}
