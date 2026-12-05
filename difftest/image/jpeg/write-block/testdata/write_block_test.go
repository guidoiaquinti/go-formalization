package jpeg

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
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

func TestGoLeanJPEGWriteBlock(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_WRITE_BLOCK_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Mode, Seed, Table, Previous, Quality, Buffered, Failure, Prefailed int
		Want                                                               string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		sink := &markerSink{failure: tc.Failure}
		e := encoder{w: sink, nBits: uint32(tc.Buffered), bits: uint32(tc.Seed%(1<<tc.Buffered)) << (32 - tc.Buffered)}
		if tc.Prefailed == 1 {
			e.err = errJPEGSink
		}
		var b block
		for j := range b {
			var value int
			switch tc.Mode {
			case 0:
				value = tc.Seed % 256
			case 1:
				value = 128
				if j == tc.Seed%64 {
					value = 255
				}
			case 2:
				value = (tc.Seed + 17*j) % 256
			case 3:
				value = ((tc.Seed + j*139 + j*j*7919) ^ (tc.Seed >> (j % 23))) % 256
			}
			b[j] = int32(value)
			e.quant[tc.Table][j] = byte(1 + (tc.Quality+19*j*tc.Mode)%255)
		}
		dc := e.writeBlock(&b, quantIndex(tc.Table), int32(tc.Previous))
		coeff := make([]string, len(b))
		for j, v := range b {
			coeff[j] = strconv.FormatInt(int64(v), 10)
		}
		if e.err != nil && e.err != errJPEGSink {
			t.Fatalf("case %d unexpected error %v", i, e.err)
		}
		got := fmt.Sprintf("%t|%d|%d|%d|%s|%d|%s", e.err != nil, sink.calls, e.bits, e.nBits, hex.EncodeToString(sink.output.Bytes()), dc, strings.Join(coeff, ","))
		if got != tc.Want {
			t.Fatalf("case %d %+v: got %q; want %q", i, tc, got, tc.Want)
		}
	}
}
