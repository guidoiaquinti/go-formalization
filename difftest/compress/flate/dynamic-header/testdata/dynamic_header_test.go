package flate

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

type dynamicHeaderFixture struct {
	Bits                                                    uint64
	NBits, NBytes, OldSink, Error, Previous, Wrote, Penalty int
	Literals, Offsets, Count, EOF, NewSink                  int
	Codes                                                   [19]uint32
	Stream                                                  []int
	Want                                                    string
}

var errDynamicSink = errors.New("dynamic sink failure")

type dynamicSink struct {
	mode   int
	writes [][]byte
}

func (s *dynamicSink) Write(p []byte) (int, error) {
	s.writes = append(s.writes, bytes.Clone(p))
	switch s.mode {
	case 1:
		return 0, errDynamicSink
	case 2:
		return len(p) / 2, nil
	default:
		return len(p), nil
	}
}

func sparseDynamic(data []byte) string {
	var entries []string
	for i, value := range data {
		if value != 0 {
			entries = append(entries, fmt.Sprintf("%d=%d", i, value))
		}
	}
	return strings.Join(entries, ",")
}

func dynamicReceipt(w *huffmanBitWriter) string {
	sink := w.writer.(*dynamicSink)
	var traces []string
	for _, write := range sink.writes {
		traces = append(traces, sparseDynamic(write))
	}
	status := 0
	if w.err != nil {
		if w.err != errDynamicSink {
			panic(w.err)
		}
		status = 2
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d,%d;%s;%s", w.bits, w.nbits, w.nbytes, w.prevHeader, status,
		sink.mode, sparseDynamic(w.bytes[:]), strings.Join(traces, "/"))
}

func dynamicState(w *huffmanBitWriter) string {
	wrote := 0
	if w.wroteHuffman {
		wrote = 1
	}
	return fmt.Sprintf("%s;%d;%d;%d,%d,%d,%d", dynamicReceipt(w), wrote, w.logNewTablePenalty,
		len(w.literalEncoding.codes), len(w.tmpLitEncoding.codes), len(w.offsetEncoding.codes), len(w.codegenEncoding.codes))
}

// This oracle assembles a logical bit sequence independent of the writer's
// chunking, and decodes the output across sink calls and pending storage.
func checkDynamicTape(t *testing.T, c dynamicHeaderFixture, w *huffmanBitWriter) {
	t.Helper()
	var want []byte
	appendBits := func(bits uint64, width int) {
		for i := range width {
			want = append(want, byte(bits>>i)&1)
		}
	}
	appendBits(c.Bits, c.NBits)
	appendBits(uint64(4+c.EOF), 3)
	appendBits(uint64(c.Literals-257), 5)
	appendBits(uint64(c.Offsets-1), 5)
	appendBits(uint64(c.Count-4), 4)
	order := [19]int{16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15}
	for _, index := range order[:c.Count] {
		appendBits(uint64(uint8(c.Codes[index])), 3)
	}
	for i := 0; i < len(c.Stream); i += 2 {
		symbol := c.Stream[i]
		code := c.Codes[symbol]
		appendBits(uint64(code>>8), int(uint8(code)))
		if symbol >= 16 {
			appendBits(uint64(c.Stream[i+1]), [3]int{2, 3, 7}[symbol-16])
		}
	}

	var data []byte
	for _, call := range w.writer.(*dynamicSink).writes {
		data = append(data, call...)
	}
	data = append(data, w.bytes[:w.nbytes]...)
	var got []byte
	for _, value := range data[c.NBytes:] {
		for i := range 8 {
			got = append(got, (value>>i)&1)
		}
	}
	for i := range w.nbits {
		got = append(got, byte(w.bits>>i)&1)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("bit tape got %v, want %v", got, want)
	}
}

func checkDynamicHeader(t *testing.T, c dynamicHeaderFixture) string {
	t.Helper()
	fresh := newHuffmanBitWriter(&dynamicSink{mode: c.NewSink})
	freshEncoders := []*huffmanEncoder{fresh.literalEncoding, fresh.tmpLitEncoding, fresh.offsetEncoding, fresh.codegenEncoding}
	for i, encoder := range freshEncoders {
		if slices.Contains(freshEncoders[:i], encoder) {
			t.Fatal("fresh encoders share identity")
		}
		for _, code := range encoder.codes {
			if code != 0 {
				t.Fatal("fresh encoder code is nonzero")
			}
		}
	}
	w := newHuffmanBitWriter(&dynamicSink{mode: c.OldSink})
	w.bits, w.nbits, w.nbytes = c.Bits, uint8(c.NBits), uint8(c.NBytes)
	w.prevHeader, w.wroteHuffman, w.logNewTablePenalty = c.Previous, c.Wrote != 0, uint(c.Penalty)
	w.bytes[0], w.bytes[245], w.bytes[263] = 165, 90, 255
	if c.Error != 0 {
		w.err = errDynamicSink
	}
	for i, code := range c.Codes {
		w.codegenEncoding.codes[i] = hcode(code)
	}
	position := 0
	for i := 0; i < len(c.Stream); i += 2 {
		w.codegen[position] = uint8(c.Stream[i])
		position++
		if c.Stream[i] >= 16 {
			w.codegen[position] = uint8(c.Stream[i+1])
			position++
		}
	}
	w.codegen[position] = 255
	before := *w
	w.writeDynamicHeader(c.Literals, c.Offsets, c.Count, c.EOF != 0)
	if c.Error == 0 && w.err == nil {
		checkDynamicTape(t, c, w)
	}
	newSink := &dynamicSink{mode: c.NewSink}
	before.literalFreq[18], before.offsetFreq[5], before.codegenFreq[3] = 3, 9, 14
	encoders := []*huffmanEncoder{before.literalEncoding, before.tmpLitEncoding, before.offsetEncoding, before.codegenEncoding}
	before.reset(newSink)
	if before.writer != newSink || before.literalFreq[18] != 3 || before.offsetFreq[5] != 9 ||
		before.codegenFreq[3] != 14 || before.codegen[position] != 255 ||
		!slices.Equal(encoders, []*huffmanEncoder{before.literalEncoding, before.tmpLitEncoding, before.offsetEncoding, before.codegenEncoding}) {
		t.Fatal("reset changed reused storage or failed to replace sink")
	}
	return strings.Join([]string{dynamicReceipt(w), dynamicState(fresh), dynamicState(&before)}, "|")
}

func TestGoLeanDynamicHeader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FLATE_DYNAMIC_HEADER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c dynamicHeaderFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d dynamic writer observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := checkDynamicHeader(t, c); got != c.Want {
			t.Fatalf("case %d %+v: pinned Go got %q, want %q", i, c, got, c.Want)
		}
	}
}

var _ io.Writer = (*dynamicSink)(nil)
