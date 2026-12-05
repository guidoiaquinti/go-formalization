package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Config int
	Data   []byte
	Want   string
}

func handBuilt(components int, progressive, adobe bool) []byte {
	data := []byte{255, 216}
	add := func(marker byte, payload []byte) {
		n := len(payload) + 2
		data = append(data, 255, marker, byte(n>>8), byte(n))
		data = append(data, payload...)
	}
	if adobe {
		add(238, []byte("Adobe000000\x00"))
	}
	sof := []byte{8, 0, 1, 0, 1, byte(components)}
	sos := []byte{byte(components)}
	for i := range components {
		sof = append(sof, byte(i+1), 17, 0)
		sos = append(sos, byte(i+1), 0)
	}
	marker := byte(192)
	if progressive {
		marker = 194
	}
	add(marker, sof)
	quant := bytes.Repeat([]byte{1}, 65)
	quant[0] = 0
	add(219, quant)
	table := make([]byte, 18)
	table[1] = 1
	add(196, table)
	table[0] = 16
	add(196, table)
	if progressive {
		add(218, append(sos, 0, 0, 0))
	} else {
		add(218, append(sos, 0, 63, 0))
	}
	return append(data, 0, 255, 217)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	total := 0
	file, err := os.CreateTemp("", "golean-jpeg-decode-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := json.NewEncoder(file)
	flush := func() error {
		if len(cases) == 0 {
			return nil
		}
		for i, got := range check.LeanRows("godiff-jpeg-decode", len(cases), &input) {
			cases[i].Want = got
		}
		if err := encoder.Encode(cases); err != nil {
			return err
		}
		total += len(cases)
		cases = cases[:0]
		input.Reset()
		return nil
	}
	add := func(config int, data []byte) {
		fmt.Fprint(&input, config)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		cases = append(cases, testCase{Config: config, Data: bytes.Clone(data)})
	}
	for config := range 2 {
		for _, n := range []int{1, 3, 4} {
			for prog := range 2 {
				for adobe := range 2 {
					data := handBuilt(n, prog == 1, adobe == 1)
					for _, cut := range []int{0, 1, 2, len(data) - 2, len(data) - 1, len(data)} {
						add(config, data[:cut])
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var data []byte
			if random.IntN(5) == 0 {
				data = handBuilt([]int{1, 3, 4}[random.IntN(3)], random.IntN(2) == 1, random.IntN(2) == 1)
			} else {
				bounds := image.Rect(0, 0, 1+random.IntN(9), 1+random.IntN(9))
				var src image.Image
				var pixels []byte
				if random.IntN(2) == 0 {
					img := image.NewGray(bounds)
					src, pixels = img, img.Pix
				} else {
					img := image.NewRGBA(bounds)
					src, pixels = img, img.Pix
				}
				base := random.IntN(256)
				for i := range pixels {
					pixels[i] = byte(base + 17*i)
				}
				var encoded bytes.Buffer
				if err := jpeg.Encode(&encoded, src, &jpeg.Options{Quality: 1 + random.IntN(100)}); err != nil {
					return err
				}
				data = encoded.Bytes()
			}
			if random.IntN(3) == 0 {
				data = data[:random.IntN(len(data)+1)]
			}
			add(0, data)
			add(1, data)
			if len(cases) >= 2048 {
				if err := flush(); err != nil {
					return err
				}
			}
		}
	}
	if err := flush(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_JPEG_DECODE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/jpeg/decode/testdata/decode_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGDecode", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched JPEG decoding on %d cases\n", total)
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
