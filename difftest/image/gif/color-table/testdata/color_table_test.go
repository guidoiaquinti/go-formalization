package gif

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanGIFColorTable(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_GIF_COLOR_TABLE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Input, Size, Transparent, Changed int
		Palette                           []struct{ Tag, R, G, B int }
		Want                              string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		p := make(color.Palette, len(tc.Palette))
		for j, c := range tc.Palette {
			switch c.Tag {
			case 0:
				p[j] = color.RGBA{R: uint8(c.R), G: uint8(c.G), B: uint8(c.B), A: 255}
			case 1:
				p[j] = color.RGBA64{R: uint16(c.R), G: uint16(c.G), B: uint16(c.B), A: 65535}
			}
		}
		size := len(p)
		if tc.Size >= 0 && tc.Size < 8 {
			size = max(size, 1<<(tc.Size+1))
		}
		dst := bytes.Repeat([]byte{165}, 3*size+1)
		n, err := encodeColorTable(dst, p, tc.Size)
		status := "ok"
		if err != nil {
			switch err.Error() {
			case "gif: cannot encode color table with more than 256 entries":
				status = "size"
			case "gif: cannot encode color table with nil entries":
				status = "nil"
			default:
				t.Fatal(err)
			}
		}
		var e encoder
		copy(e.globalColorTable[:], dst[:3*len(p)])
		copy(e.localColorTable[:], dst[:3*len(p)])
		if tc.Changed >= 0 {
			e.localColorTable[3*tc.Changed] ^= 255
		}
		match := e.colorTablesMatch(len(p), tc.Transparent)
		fields := make([]string, len(dst))
		for j, b := range dst {
			fields[j] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%d|%s|%d|%t|%s", log2(tc.Input), status, n, match, strings.Join(fields, ","))
		if got != tc.Want {
			t.Fatalf("case %d: got %q, want %q", i, got, tc.Want)
		}
	}
}
