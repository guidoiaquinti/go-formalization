package png

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"image"
	"image/color"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type pngReusePool struct{ spare *EncoderBuffer }

func (p *pngReusePool) Get() *EncoderBuffer  { b := p.spare; p.spare = nil; return b }
func (p *pngReusePool) Put(b *EncoderBuffer) { p.spare = b }

func TestGoLeanPNGEncode(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_PNG_ENCODE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		W, H, Layout, Entries, Mode, Level int
		Pixels                             []byte
		Want                               string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	wire := func(raw []byte) string {
		parts := make([]string, len(raw))
		for j, b := range raw {
			parts[j] = strconv.Itoa(int(b))
		}
		return strings.Join(parts, ",")
	}
	normalize := func(stream []byte, err error) string {
		if err != nil {
			if strings.Contains(err.Error(), "invalid image size") {
				return "size"
			}
			if strings.Contains(err.Error(), "bad palette length") {
				return "length"
			}
			t.Fatal(err)
		}
		if len(stream) < 8 || string(stream[:8]) != pngHeader {
			t.Fatal("missing PNG signature")
		}
		metadata := bytes.Clone(stream[:8])
		var compressed, ending []byte
		for data := stream[8:]; len(data) > 0; {
			if len(data) < 12 {
				t.Fatal("truncated output chunk")
			}
			length := int(binary.BigEndian.Uint32(data))
			if length < 0 || length > len(data)-12 {
				t.Fatal("invalid chunk length")
			}
			full := data[:12+length]
			if crc32.ChecksumIEEE(full[4:8+length]) != binary.BigEndian.Uint32(full[8+length:]) {
				t.Fatal("invalid emitted CRC")
			}
			switch string(full[4:8]) {
			case "IDAT":
				compressed = append(compressed, full[8:8+length]...)
			case "IEND":
				ending = append(ending, full...)
			default:
				metadata = append(metadata, full...)
			}
			data = data[len(full):]
		}
		z, err := zlib.NewReader(bytes.NewReader(compressed))
		if err != nil {
			t.Fatal(err)
		}
		rows, err := io.ReadAll(z)
		if err != nil {
			t.Fatal(err)
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		return wire(metadata) + ":" + wire(rows) + ":" + wire(ending)
	}
	for i, tc := range cases {
		bounds := image.Rect(2, 3, 2+tc.W, 3+tc.H)
		var m image.Image
		switch tc.Layout {
		case 0:
			m = &image.Gray{Pix: tc.Pixels, Stride: tc.W, Rect: bounds}
		case 1:
			m = &image.Gray16{Pix: tc.Pixels, Stride: 2 * tc.W, Rect: bounds}
		case 2:
			m = &image.NRGBA{Pix: tc.Pixels, Stride: 4 * tc.W, Rect: bounds}
		case 3:
			m = &image.NRGBA64{Pix: tc.Pixels, Stride: 8 * tc.W, Rect: bounds}
		case 4:
			p := make(color.Palette, tc.Entries)
			for j := range p {
				a := byte(255)
				if tc.Mode == 1 && j%2 == 0 {
					a = 128
				}
				p[j] = color.NRGBA{byte(j), byte(j + 1), byte(j + 2), a}
			}
			m = &image.Paletted{Pix: tc.Pixels, Stride: tc.W, Rect: bounds, Palette: p}
		}
		var sink bytes.Buffer
		err := Encode(&sink, m)
		standard := normalize(sink.Bytes(), err)
		sink.Reset()
		e := Encoder{CompressionLevel: CompressionLevel(tc.Level), BufferPool: &pngReusePool{}}
		err = e.Encode(&sink, m)
		configured := normalize(sink.Bytes(), err)
		got := standard + "|" + configured
		if got != tc.Want {
			t.Fatalf("case %d %+v: got %q; want %q", i, tc, got, tc.Want)
		}
	}
}
