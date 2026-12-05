package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"log"
	"math/rand/v2"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var errSink = errors.New("JPEG test sink failure")

type sink struct {
	bytes.Buffer
	calls, failure int
}

func (s *sink) attempt() error {
	s.calls++
	if s.calls == s.failure {
		return errSink
	}
	return nil
}

func (s *sink) Write(data []byte) (int, error) {
	if err := s.attempt(); err != nil {
		return 0, err
	}
	return s.Buffer.Write(data)
}

func (s *sink) WriteByte(b byte) error {
	if err := s.attempt(); err != nil {
		return err
	}
	return s.Buffer.WriteByte(b)
}

func (s *sink) Flush() error { return s.attempt() }

type boundedImage struct {
	image.Image
	rect image.Rectangle
}

func (b boundedImage) Bounds() image.Rectangle { return b.rect }

type testCase struct {
	mode, seed, width, height, quality, failure, defaultQuality, direct int
}

func (tc testCase) source() image.Image {
	bounds := image.Rect(3, 5, 3+tc.width, 5+tc.height)
	if tc.width >= 65536 || tc.height >= 65536 {
		return boundedImage{rect: bounds}
	}
	plane := func(data []byte, bias int) {
		for j := range data {
			data[j] = byte(tc.seed + 17*j + bias)
		}
	}
	switch tc.mode {
	case 0:
		gray := image.NewGray(bounds)
		plane(gray.Pix, 0)
		return gray
	case 2:
		ycbcr := image.NewYCbCr(bounds, image.YCbCrSubsampleRatio420)
		plane(ycbcr.Y, 0)
		plane(ycbcr.Cb, 1)
		plane(ycbcr.Cr, 2)
		return ycbcr
	default:
		rgba := image.NewRGBA(bounds)
		plane(rgba.Pix, 0)
		if tc.mode == 3 {
			return struct{ image.Image }{rgba}
		}
		return rgba
	}
}

func (tc testCase) observe() string {
	opts := &jpeg.Options{Quality: tc.quality}
	if tc.defaultQuality == 1 {
		opts = nil
	}
	src := tc.source()
	var buf sink
	buf.failure = tc.failure
	if tc.width >= 65536 || tc.height >= 65536 {
		err := jpeg.Encode(&buf, src, opts)
		if err != nil && err.Error() == "jpeg: image is too large to encode" && buf.calls == 0 {
			return "large"
		}
		return fmt.Sprintf("unexpected size result %v, %d writes", err, buf.calls)
	}
	if tc.direct == 1 {
		err := jpeg.Encode(&buf, src, opts)
		if err != nil && err != errSink {
			return fmt.Sprintf("unexpected error %v", err)
		}
		return fmt.Sprintf("%t|%d|%x", err != nil, buf.calls, buf.Bytes())
	}
	var plain bytes.Buffer
	err := jpeg.Encode(&plain, src, opts)
	if err != nil {
		return fmt.Sprintf("unexpected buffered error %v", err)
	}
	return fmt.Sprintf("false|0|%x", plain.Bytes())
}

func main() {
	var input bytes.Buffer
	var cases []testCase
	total := 0
	flush := func() {
		for i, lean := range check.LeanRows("godiff-jpeg-encode", len(cases), &input) {
			if got := cases[i].observe(); got != lean {
				log.Fatalf("case %d %+v: Go %s, Lean %s", total+i, cases[i], got, lean)
			}
		}
		total += len(cases)
		cases = cases[:0]
		input.Reset()
	}
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d\n", tc.mode, tc.seed, tc.width, tc.height,
			tc.quality, tc.failure, tc.defaultQuality, tc.direct)
		cases = append(cases, tc)
		if len(cases) == 4096 {
			flush()
		}
	}
	for mode := range 4 {
		for _, size := range []int{0, 1, 7, 9, 16, 17, 65536} {
			for _, q := range []int{-10, 1, 49, 50, 75, 100, 120} {
				add(testCase{mode: mode, width: size, height: 1, quality: q, direct: 1})
			}
		}
	}
	add(testCase{width: 1, height: 65536, direct: 1})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{mode: random.IntN(4), seed: random.IntN(256), width: 1 + random.IntN(8),
				height: 1 + random.IntN(8), quality: random.IntN(150) - 25, defaultQuality: random.IntN(8) / 7,
				direct: random.IntN(2)}
			if tc.direct == 1 {
				tc.failure = random.IntN(4) * random.IntN(512)
			}
			add(tc)
		}
	}
	flush()
	fmt.Printf("Go and Lean matched JPEG Encode on %d cases\n", total)
}
