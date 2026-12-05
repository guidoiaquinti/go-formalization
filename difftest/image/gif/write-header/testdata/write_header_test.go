package gif

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"os"
	"strconv"
	"strings"
	"testing"
)

var errHeaderSink = errors.New("GIF header test sink failure")

type headerSink struct {
	output         bytes.Buffer
	calls, failure int
}

func (s *headerSink) Write(data []byte) (int, error) {
	s.calls++
	if s.calls == s.failure {
		return 0, errHeaderSink
	}
	return s.output.Write(data)
}
func (s *headerSink) WriteByte(b byte) error { _, err := s.Write([]byte{b}); return err }
func (s *headerSink) Flush() error           { return nil }

func TestGoLeanGIFWriteHeader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_GIF_WRITE_HEADER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Width, Height, Background, Frames, Loops, Size, Missing, Failure, Prefailed int
		Want                                                                        string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		palette := make(color.Palette, tc.Size)
		for j := range palette {
			if j != tc.Missing {
				palette[j] = color.RGBA{R: byte(j), G: byte(j + 17), B: byte(j + 31), A: 255}
			}
		}
		sink := &headerSink{failure: tc.Failure}
		e := encoder{w: sink, g: GIF{Image: make([]*image.Paletted, tc.Frames), LoopCount: tc.Loops,
			Config: image.Config{ColorModel: palette, Width: tc.Width, Height: tc.Height}, BackgroundIndex: byte(tc.Background)}}
		if tc.Prefailed == 1 {
			e.err = errHeaderSink
		}
		e.writeHeader()
		status := "ok"
		if e.err == errHeaderSink {
			status = "sink"
		} else if e.err != nil {
			switch e.err.Error() {
			case "gif: cannot encode color table with nil entries":
				status = "nil"
			case "gif: cannot encode color table with more than 256 entries":
				status = "size"
			default:
				t.Fatal(e.err)
			}
		}
		fields := make([]string, sink.output.Len())
		for j, b := range sink.output.Bytes() {
			fields[j] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%s|%d|%d|%s", status, e.globalCT, sink.calls, strings.Join(fields, ","))
		if got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
	t.Run("write-after-sink-error", func(t *testing.T) {
		palette := color.Palette{color.Black, color.White}
		frame := image.NewPaletted(image.Rect(0, 0, 1, 1), palette)
		sink := &headerSink{failure: 2}
		g := GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{0, 0}, Config: image.Config{Width: 1, Height: 1, ColorModel: palette}}
		err := EncodeAll(sink, &g)
		if err != errHeaderSink || sink.calls != 3 || sink.output.String() != "GIF89aNETSCAPE2.0" {
			t.Fatalf("pinned result changed: calls=%d output=%q error=%v", sink.calls, sink.output.String(), err)
		}
	})
}
