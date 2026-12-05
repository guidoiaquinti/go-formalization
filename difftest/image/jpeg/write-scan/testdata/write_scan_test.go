package jpeg

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"os"
	"testing"
)

var errJPEGSink = errors.New("JPEG test sink failure")

type markerSink struct {
	output         bytes.Buffer
	calls, failure int
}

func (s *markerSink) attempt() error {
	s.calls++
	if s.calls == s.failure {
		return errJPEGSink
	}
	return nil
}
func (s *markerSink) Write(data []byte) (int, error) {
	if err := s.attempt(); err != nil {
		return 0, err
	}
	return s.output.Write(data)
}
func (s *markerSink) WriteByte(b byte) error {
	if err := s.attempt(); err != nil {
		return err
	}
	return s.output.WriteByte(b)
}
func (s *markerSink) Flush() error { return s.attempt() }

func TestGoLeanJPEGWriteScan(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_WRITE_SCAN_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Mode, Seed, Width, Height, Quality, Failure, Prefailed int
		Want                                                   string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		sink := &markerSink{failure: tc.Failure}
		e := encoder{w: sink}
		if tc.Prefailed == 1 {
			e.err = errJPEGSink
		}
		for table := range e.quant {
			for j := range e.quant[table] {
				e.quant[table][j] = byte(1 + (tc.Quality+19*j+table)%255)
			}
		}
		plane := func(data []byte, bias int) {
			for j := range data {
				data[j] = byte(tc.Seed + 17*j + bias)
			}
		}
		bounds := image.Rect(3, 5, 3+tc.Width, 5+tc.Height)
		var src image.Image
		switch tc.Mode {
		case 0:
			gray := image.NewGray(bounds)
			plane(gray.Pix, 0)
			src = gray
		case 2:
			ycbcr := image.NewYCbCr(bounds, image.YCbCrSubsampleRatio420)
			plane(ycbcr.Y, 0)
			plane(ycbcr.Cb, 1)
			plane(ycbcr.Cr, 2)
			src = ycbcr
		default:
			rgba := image.NewRGBA(bounds)
			plane(rgba.Pix, 0)
			src = rgba
			if tc.Mode == 3 {
				src = struct{ image.Image }{rgba}
			}
		}
		e.writeSOS(src)
		if e.err != nil && e.err != errJPEGSink {
			t.Fatalf("case %d unexpected error %v", i, e.err)
		}
		got := fmt.Sprintf("%t|%d|%d|%d|%s", e.err != nil, sink.calls, e.bits, e.nBits, hex.EncodeToString(sink.output.Bytes()))
		if got != tc.Want {
			t.Fatalf("case %d %+v: got %q; want %q", i, tc, got, tc.Want)
		}
	}
}
