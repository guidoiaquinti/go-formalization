package flate

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type compressorStreamFixture struct {
	Op, Mode, Sink, WriterError, Sticky, Capacity, Before, Size, Seed, Style int
	Want                                                                     string
}

func streamErrorCode(err error) int {
	switch err {
	case nil:
		return 0
	case blockWriterFailure:
		return 2
	case InternalError("writeBytes with unfinished bits"):
		return 3
	case errWriterClosed:
		return 4
	default:
		return 5
	}
}

func presetStreamError(code int) error {
	switch code {
	case 2:
		return blockWriterFailure
	case 4:
		return errWriterClosed
	default:
		return nil
	}
}

func streamTrace(t *testing.T, c compressorStreamFixture) string {
	t.Helper()
	sink := &observedBlockSink{mode: c.Sink}
	level := NoCompression
	if c.Mode != 0 {
		level = HuffmanOnly
	}
	p, err := NewWriter(sink, level)
	if err != nil {
		t.Fatal(err)
	}
	d := &p.d
	if c.Op == 0 {
		d.window = make([]byte, c.Capacity)
	}
	d.windowEnd = int32(min(c.Before, len(d.window)))
	for i := range int(d.windowEnd) {
		d.window[i] = blockByte(c.Seed+5, c.Style%4, i)
	}
	d.err = presetStreamError(c.Sticky)
	d.w.err = presetStreamError(c.WriterError)
	d.sync = c.Style&4 != 0
	initial := bytes.Clone(d.window[:d.windowEnd])
	data := blockInputBytes(c.Size, c.Seed, c.Style%4)
	var steps []string
	record := func(n int, err error) { steps = append(steps, fmt.Sprintf("%d:%d", n, streamErrorCode(err))) }
	switch c.Op {
	case 0:
		record(d.fillBlock(data), nil)
	case 1:
		record(0, d.writeStoredBlock(data))
	case 2:
		d.store()
	case 3:
		d.deflateHuff()
	default:
		put, flush, close := d.write, d.syncFlush, d.close
		if c.Op == 5 {
			put, flush, close = p.Write, p.Flush, p.Close
		}
		n, err := put(data)
		record(n, err)
		if c.Style%2 == 0 {
			record(0, flush())
		}
		second := data[:min(3, len(data))]
		n, err = put(second)
		record(n, err)
		record(0, flush())
		record(0, close())
		record(0, close())
		record(put([]byte{'A'}))
		if d.err == errWriterClosed && c.Sticky == 0 && c.WriterError == 0 {
			r := NewReader(bytes.NewReader(bytes.Join(sink.writes, nil)))
			got, err := io.ReadAll(r)
			want := append(append(initial, data...), second...)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("compressor stream round trip mode=%d size=%d style=%d: got %d bytes want %d error %v",
					c.Mode, c.Size, c.Style, len(got), len(want), err)
			}
			if err := r.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
	seen := min(len(d.window), c.Before+c.Size+3)
	return strings.Join(steps, "|") + "|" + fmt.Sprintf("%d:%d:%t:%d:%t:%d|", len(d.window), d.windowEnd, d.sync,
		streamErrorCode(d.err), d.w.writer == nil, hashBlockWords(blockFNV, d.window[:seen])) + viewBlockWriter(d.w, sink)
}

func TestGoLeanCompressorStream(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLATE_COMPRESSOR_STREAM"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []compressorStreamFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if row := streamTrace(t, c); row != c.Want {
			t.Fatalf("row %d op %d mode %d sink %d writererr %d sticky %d cap %d before %d size %d seed %d style %d: Go %q, Lean %q",
				i, c.Op, c.Mode, c.Sink, c.WriterError, c.Sticky, c.Capacity, c.Before, c.Size, c.Seed, c.Style, row, c.Want)
		}
	}
	t.Logf("%d compressor stream observations agree", len(cases))
}
