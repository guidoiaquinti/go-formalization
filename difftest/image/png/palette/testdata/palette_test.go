package png

import (
	"bytes"
	"encoding/binary"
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

type declaredOpacity struct {
	image.Image
	value bool
}

func (m declaredOpacity) Opaque() bool { return m.value }

func TestGoLeanPNGPalette(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_PNG_PALETTE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		CB, Depth, PLen, TLen, Capacity, Seed, Corrupt, Size, Mode, Fast int
		Want                                                             string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	render := func(raw []byte) string {
		parts := make([]string, len(raw))
		for j, b := range raw {
			parts[j] = strconv.Itoa(int(b))
		}
		return strings.Join(parts, ",")
	}
	rgba := func(p color.Palette) string {
		var data []byte
		for _, c := range p {
			switch c := c.(type) {
			case color.RGBA:
				data = append(data, c.R, c.G, c.B, c.A)
			case color.NRGBA:
				data = append(data, c.R, c.G, c.B, c.A)
			default:
				t.Fatal("unexpected palette color")
			}
		}
		return render(data)
	}
	status := func(err error) string {
		switch err {
		case nil:
			return "ok"
		case io.EOF:
			return "EOF"
		case io.ErrUnexpectedEOF:
			return "short"
		case FormatError("bad PLTE length"), FormatError("bad tRNS length"):
			return "length"
		case FormatError("PLTE, color type mismatch"), FormatError("tRNS, color type mismatch"):
			return "type"
		case FormatError("invalid checksum"):
			return "checksum"
		default:
			return err.Error()
		}
	}
	for i, tc := range cases {
		payload := func(tag string, length int) []byte {
			data := make([]byte, length)
			for j := range data {
				data[j] = byte(tc.Seed + j)
			}
			checksum := crc32.ChecksumIEEE(append([]byte(tag), data...))
			if tc.Corrupt == 1 {
				checksum ^= 1
			}
			data = append(binary.BigEndian.AppendUint32(data, checksum), 42)
			return data[:min(tc.Capacity, len(data))]
		}
		pdata := payload("PLTE", tc.PLen)
		source := bytes.NewReader(pdata)
		d := decoder{r: source, cb: tc.CB, depth: tc.Depth, crc: crc32.NewIEEE()}
		d.crc.Write([]byte("PLTE"))
		pErr := d.parsePLTE(uint32(tc.PLen))
		parsed := fmt.Sprintf("%s|%d|%s", status(pErr), len(pdata)-source.Len(), rgba(d.palette))
		tdata := payload("tRNS", tc.TLen)
		source.Reset(tdata)
		d.crc.Reset()
		d.crc.Write([]byte("tRNS"))
		d.palette = make(color.Palette, 256)
		for j := range d.palette {
			d.palette[j] = color.RGBA{A: 255}
		}
		d.palette[0], d.palette[1] = color.RGBA{1, 2, 3, 255}, color.RGBA{4, 5, 6, 255}
		d.palette = d.palette[:2]
		tErr := d.parsetRNS(uint32(tc.TLen))
		trans := fmt.Sprintf("%s|%d|%s|%s|%t", status(tErr), len(tdata)-source.Len(), rgba(d.palette), render(d.transparent[:]), d.useTransparent)
		palette := make(color.Palette, tc.Size)
		m := image.NewNRGBA(image.Rect(2, 3, 2+tc.Size, 4))
		for j := range palette {
			a := byte(255)
			if tc.Mode == 1 && j%2 == 0 {
				a = byte(tc.Seed)
			}
			c := color.NRGBA{byte(j), byte(j + 1), byte(j + 2), a}
			palette[j] = c
			m.SetNRGBA(2+j, 3, c)
		}
		var img image.Image = struct{ image.Image }{m}
		if tc.Fast >= 0 {
			img = declaredOpacity{img, tc.Fast == 1}
		}
		var sink bytes.Buffer
		e := encoder{w: &sink}
		e.writePLTEAndTRNS(palette)
		writeStatus := "ok"
		if e.err != nil {
			if e.err != FormatError(fmt.Sprintf("bad palette length: %d", tc.Size)) {
				t.Fatal(e.err)
			}
			writeStatus = "length"
		}
		got := fmt.Sprintf("%s|%s|%s|%s|%t", parsed, trans, writeStatus, render(sink.Bytes()), opaque(img))
		if got != tc.Want {
			t.Fatalf("case %d %+v: got %q; want %q", i, tc, got, tc.Want)
		}
	}
}
