package main

import (
	"bytes"
	"compress/lzw"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Data []byte
	Want string
}

func imageData(left, top, w, h, flags, lit byte, pixels []byte) []byte {
	data := []byte{44, left, 0, top, 0, w, 0, h, 0, flags}
	if flags&128 != 0 {
		data = append(data, 9, 10, 11, 12, 13, 14)
	}
	var compressed bytes.Buffer
	z := lzw.NewWriter(&compressed, lzw.LSB, 2)
	if _, err := z.Write(pixels); err != nil {
		panic(err)
	}
	if err := z.Close(); err != nil {
		panic(err)
	}
	data = append(data, lit, byte(compressed.Len()))
	data = append(data, compressed.Bytes()...)
	return append(data, 0)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(data []byte) {
		fmt.Fprint(&input, 0)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{Data: data})
	}
	header := append([]byte("GIF89a"), 10, 0, 10, 0, 128, 1, 0, 1, 2, 3, 4, 5, 6)
	for _, label := range []byte{0, 33, 44, 59} {
		add(append(bytes.Clone(header), label))
	}
	add(nil)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := bytes.Clone(header)
			if random.IntN(5) == 0 {
				data[10] = 0
				data = data[:13]
			}
			if random.IntN(3) == 0 {
				data = append(data, 33, 255, 11)
				data = append(data, []byte("NETSCAPE2.0")...)
				data = append(data, 3, 1, byte(random.Uint32()), byte(random.Uint32()), 0)
			}
			for range 1 + random.IntN(2) {
				w, h := 1+random.IntN(4), 1+random.IntN(6)
				left, top := random.IntN(4), random.IntN(4)
				flags := []byte{0, 64, 128, 192}[random.IntN(4)]
				lit := byte(2)
				pixels := make([]byte, w*h)
				for i := range pixels {
					pixels[i] = byte(random.IntN(2))
				}
				switch random.IntN(12) {
				case 0:
					left = 10
				case 1:
					lit = 1
				case 2:
					pixels = pixels[:len(pixels)-1]
				case 3:
					pixels = append(pixels, 1)
				case 4:
					pixels[0] = 3
				}
				if random.IntN(2) == 0 {
					data = append(data, 33, 249, 4, byte(random.IntN(8)*4+random.IntN(2)), byte(random.Uint32()), byte(random.Uint32()), byte(random.IntN(4)), 0)
				}
				data = append(data, imageData(byte(left), byte(top), byte(w), byte(h), flags, lit, pixels)...)
			}
			data = append(data, 59)
			add(data)
		}
	}
	for i, got := range check.LeanRows("godiff-gif-decode-frames", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-gif-decode-frames-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_GIF_DECODE_FRAMES_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/gif/decode-frames/testdata/decode_frames_test.go"
	if err := check.TestInPackage("image/gif", "TestGoLeanGIFDecodeFrames", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GIF frame decoding on %d streams\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
