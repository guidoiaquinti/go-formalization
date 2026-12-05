package jpeg

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"os"
	"slices"
	"strconv"
	"strings"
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

func TestGoLeanJPEGWriterMarkers(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_WRITER_MARKERS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Mode, Seed, Width, Height, Components, Failure, Prefailed, BitCount, Buffered int
		Want                                                                          string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		if tc.Mode == 6 {
			tables := make([]string, len(theHuffmanSpec))
			for j, spec := range theHuffmanSpec {
				var fresh huffmanLUT
				fresh.init(spec)
				if !slices.Equal(fresh, theHuffmanLUT[j]) {
					t.Fatalf("table %d: init mismatch", j)
				}
				fields := make([]string, len(fresh))
				for k, word := range fresh {
					fields[k] = strconv.FormatUint(uint64(word), 10)
				}
				tables[j] = strings.Join(fields, ",")
			}
			if got := strings.Join(tables, "|"); got != tc.Want {
				t.Fatalf("case %d: compiled tables differ", i)
			}
			continue
		}
		sink := &markerSink{failure: tc.Failure}
		e := encoder{w: sink, nBits: uint32(tc.Buffered), bits: uint32(tc.Seed%(1<<tc.Buffered)) << (32 - tc.Buffered)}
		if tc.Prefailed == 1 {
			e.err = errJPEGSink
		}
		switch tc.Mode {
		case 0:
			e.writeMarkerHeader(byte(tc.Seed), tc.Width)
		case 1:
			for j := range e.quant {
				for k := range e.quant[j] {
					e.quant[j][k] = byte(tc.Seed + 17*(64*j+k))
				}
			}
			e.writeDQT()
		case 2:
			e.writeSOF0(image.Pt(tc.Width, tc.Height), tc.Components)
		case 3:
			e.writeDHT(tc.Components)
		case 4:
			e.emit(uint32(tc.Seed%(1<<tc.BitCount)), uint32(tc.BitCount))
		case 5:
			e.write([]byte{byte(tc.Seed)})
			e.writeByte(byte(tc.Seed))
			e.flush()
		}
		if e.err != nil && e.err != errJPEGSink {
			t.Fatalf("case %d unexpected error %v", i, e.err)
		}
		got := fmt.Sprintf("%t|%d|%d|%d|%s", e.err != nil, sink.calls, e.bits, e.nBits, hex.EncodeToString(sink.output.Bytes()))
		if got != tc.Want {
			t.Fatalf("case %d %+v: got %q; want %q", i, tc, got, tc.Want)
		}
	}
}
