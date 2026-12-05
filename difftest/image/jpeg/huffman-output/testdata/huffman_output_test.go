package jpeg

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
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

func TestGoLeanJPEGHuffmanOutput(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_HUFFMAN_OUTPUT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Mode, Table, Run, Value, Seed, Buffered, Failure, Prefailed int
		Want                                                        string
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
		if tc.Mode == 0 {
			e.emitHuff(huffIndex(tc.Table), int32(tc.Value))
		} else {
			e.emitHuffRLE(huffIndex(tc.Table), int32(tc.Run), int32(tc.Value))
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
