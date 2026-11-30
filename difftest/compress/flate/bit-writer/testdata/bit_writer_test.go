package flate

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type goLeanBitFixture struct {
	Bits             uint64
	NBits            uint8
	NBytes, Previous int
	EOB              uint32
	Status, Sink     int
	Value            uint32
	Width            uint8
	Code             uint32
	Length           uint16
	EOF              bool
	Payload          []byte
	Want             string
}

var goLeanPriorErr = errors.New("prior writer error")
var goLeanSinkErr = errors.New("sink write error")

type goLeanSink struct {
	mode  int
	calls [][]byte
}

func (s *goLeanSink) Write(data []byte) (int, error) {
	s.calls = append(s.calls, bytes.Clone(data))
	switch {
	case s.mode == 1 && len(s.calls) == 1, s.mode == 3 && len(s.calls) == 2:
		return 0, goLeanSinkErr
	case s.mode == 2 && len(data) > 0:
		return len(data) - 1, nil
	default:
		return len(data), nil
	}
}

func goLeanSparse(data []byte) string {
	buf := []string{}
	for i, b := range data {
		if b != 0 {
			buf = append(buf, fmt.Sprintf("%d=%d", i, b))
		}
	}
	return fmt.Sprintf("%d:%s", len(data), strings.Join(buf, ","))
}

func TestGoLeanBitWriter(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FLATE_BIT_WRITER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var row goLeanBitFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		var results []string
		for _, apply := range []func(*huffmanBitWriter){
			func(w *huffmanBitWriter) { w.write(row.Payload) },
			func(w *huffmanBitWriter) { w.writeBits(int32(row.Value), row.Width) },
			func(w *huffmanBitWriter) { w.writeCode(hcode(row.Code)) },
			func(w *huffmanBitWriter) { w.nbits += 48; w.flushBits() },
			func(w *huffmanBitWriter) { w.writeBytes(row.Payload) },
			(*huffmanBitWriter).flush,
			func(w *huffmanBitWriter) { w.writeFixedHeader(row.EOF) },
			func(w *huffmanBitWriter) { w.writeStoredHeader(int(row.Length), row.EOF) },
		} {
			sink := &goLeanSink{mode: row.Sink}
			w := huffmanBitWriter{
				writer: sink, bits: row.Bits, nbits: row.NBits, nbytes: uint8(row.NBytes), prevHeader: row.Previous,
				literalEncoding: &huffmanEncoder{codes: make([]hcode, endBlockMarker+1)},
			}
			w.literalEncoding.codes[endBlockMarker] = hcode(row.EOB)
			w.bytes[0], w.bytes[245], w.bytes[263] = 165, 90, 255
			if row.Status != 0 {
				w.err = goLeanPriorErr
			}
			apply(&w)
			status := 0
			switch w.err {
			case nil:
			case goLeanPriorErr:
				status = 1
			case goLeanSinkErr:
				status = 2
			case InternalError("writeBytes with unfinished bits"):
				status = 3
			default:
				t.Fatalf("row %d: unexpected error %v", n, w.err)
			}
			var calls []string
			for _, call := range sink.calls {
				calls = append(calls, goLeanSparse(call))
			}
			results = append(results, fmt.Sprintf("%d,%d,%d,%d,%d;%s;%s", w.bits, w.nbits, w.nbytes, w.prevHeader, status,
				goLeanSparse(w.bytes[:]), strings.Join(calls, "/")))
		}
		if got := strings.Join(results, "|"); got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
