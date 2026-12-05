package gif

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

var errTestSink = errors.New("GIF test sink failure")

type gifSink struct {
	output         bytes.Buffer
	calls, failure int
}

func (s *gifSink) attempt() error {
	s.calls++
	if s.calls == s.failure {
		return errTestSink
	}
	return nil
}
func (s *gifSink) Write(data []byte) (int, error) {
	if err := s.attempt(); err != nil {
		return 0, err
	}
	return s.output.Write(data)
}
func (s *gifSink) WriteByte(b byte) error {
	if err := s.attempt(); err != nil {
		return err
	}
	return s.output.WriteByte(b)
}
func (s *gifSink) Flush() error { return s.attempt() }

func TestGoLeanGIFBlockWriter(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_GIF_BLOCK_WRITER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Size, Seed, Failure, Prefailed, Single int
		Want                                   string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		sink := &gifSink{failure: tc.Failure}
		e := encoder{w: sink}
		if tc.Prefailed == 1 {
			e.err = errTestSink
		}
		e.buf[0] = 1
		b := blockWriter{e: &e}
		b.setup()
		initial := e.buf[0]
		var count int
		var err error
		if tc.Single == 1 {
			err = b.WriteByte(byte(tc.Seed))
			if err == nil {
				count = 1
			}
		} else {
			data := make([]byte, tc.Size)
			for j := range data {
				data[j] = byte(tc.Seed + j)
			}
			count, err = b.Write(data)
		}
		flush := b.Flush()
		if (err != nil && err != errTestSink) || (flush != nil && flush != errTestSink) || (tc.Size > 0 && tc.Single == 0 && err != flush) {
			t.Fatalf("case %d: unexpected error identity", i)
		}
		pending := e.buf[0]
		b.close()
		fields := make([]string, sink.output.Len())
		for j, b := range sink.output.Bytes() {
			fields[j] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%d|%d|%t|%d|%t|%d|%s", initial, count, flush != nil, pending, e.err != nil, sink.calls, strings.Join(fields, ","))
		if got != tc.Want {
			t.Fatalf("case %d: got %q, want %q", i, got, tc.Want)
		}
	}
}
