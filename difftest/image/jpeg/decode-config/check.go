package main

import (
	"bytes"
	"fmt"
	"image/color"
	"image/jpeg"
	"io"
	"log"
	"math/rand/v2"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var codes = map[error]int{
	jpeg.FormatError("multiple SOF markers"):               1,
	jpeg.UnsupportedError("number of components"):          2,
	io.ErrUnexpectedEOF:                                    3,
	jpeg.UnsupportedError("precision"):                     4,
	jpeg.FormatError("SOF has wrong length"):               5,
	jpeg.FormatError("repeated component identifier"):      6,
	jpeg.FormatError("bad Tq value"):                       7,
	jpeg.FormatError("luma/chroma subsampling ratio"):      8,
	jpeg.UnsupportedError("luma/chroma subsampling ratio"): 9,
	jpeg.FormatError("missing SOI marker"):                 10,
	jpeg.FormatError("short segment length"):               11,
	jpeg.FormatError("unknown marker"):                     12,
	jpeg.UnsupportedError("unknown marker"):                13,
	jpeg.FormatError("missing SOS marker"):                 14,
	jpeg.FormatError("missing SOF marker"):                 15,
}

func observe(data []byte) string {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		if code, ok := codes[err]; ok && cfg.Width == 0 && cfg.Height == 0 && cfg.ColorModel == nil {
			return fmt.Sprintf("error:%d", code)
		}
		return fmt.Sprintf("unexpected config %+v and error %v", cfg, err)
	}
	var model int
	switch cfg.ColorModel {
	case color.GrayModel:
		model = 1
	case color.YCbCrModel:
		model = 2
	case color.RGBAModel:
		model = 3
	case color.CMYKModel:
		model = 4
	}
	return fmt.Sprintf("%d:%d:%d", model, cfg.Width, cfg.Height)
}

func segment(data []byte, marker byte, payload []byte) []byte {
	size := len(payload) + 2
	data = append(data, 255, marker, byte(size>>8), byte(size))
	return append(data, payload...)
}

func frame(n, w, h int, rgb bool) []byte {
	data := []byte{8, byte(h >> 8), byte(h), byte(w >> 8), byte(w), byte(n)}
	for i := range n {
		id := byte(i + 1)
		if rgb && n == 3 {
			id = "RGB"[i]
		}
		data = append(data, id, 17, byte(i))
	}
	return data
}

func main() {
	var input bytes.Buffer
	var cases [][]byte
	add := func(data []byte) {
		input.WriteByte('0')
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		cases = append(cases, bytes.Clone(data))
	}
	for _, data := range [][]byte{nil, {255}, {0, 216}, {255, 216, 255, 217}, {255, 216, 255, 218, 0, 2},
		{255, 216, 255, 255, 0, 0, 2}, {255, 216, 255, 191, 0, 2}, {255, 216, 255, 195, 0, 2}} {
		add(data)
	}
	for _, n := range []int{1, 3, 4} {
		for _, marker := range []byte{192, 193, 194} {
			for _, jfif := range []bool{false, true} {
				data := []byte{255, 216}
				if jfif {
					data = segment(data, 224, []byte("JFIF\x00"))
				}
				data = segment(data, marker, frame(n, 19, 17, true))
				data = segment(data, 218, nil)
				for cut := 0; cut <= len(data); cut++ {
					add(data[:cut])
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			n := []int{1, 3, 4}[random.IntN(3)]
			data := []byte{255, 216}
			if random.IntN(4) == 0 {
				data = append(data, 1, 2, 255, 0, 3, 255, 208)
			}
			if random.IntN(3) == 0 {
				data = segment(data, 224, []byte("JFIF\x00"))
			}
			if random.IntN(3) == 0 {
				adobe := []byte("Adobe000000\x00")
				adobe[11] = byte(random.IntN(3))
				data = segment(data, 238, adobe)
			}
			header := frame(n, random.IntN(65536), random.IntN(65536), random.IntN(2) == 0)
			if random.IntN(5) == 0 {
				header[random.IntN(len(header))] = byte(random.Uint32())
			}
			data = segment(data, byte(192+random.IntN(3)), header)
			if random.IntN(3) == 0 {
				data = segment(data, 219, []byte{1, 2})
			}
			data = segment(data, 218, nil)
			if random.IntN(5) == 0 {
				data = data[:random.IntN(len(data)+1)]
			}
			add(data)
		}
	}
	for i, lean := range check.LeanRows("godiff-jpeg-decode-config", len(cases), &input) {
		if goValue := observe(cases[i]); goValue != lean {
			log.Fatalf("case %d (%x): Go %s, Lean %s", i, cases[i], goValue, lean)
		}
	}
	fmt.Printf("Go and Lean matched JPEG DecodeConfig on %d cases (%d fixed)\n", len(cases), fixed)
}
