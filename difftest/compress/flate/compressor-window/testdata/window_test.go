package flate

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type compressorWindowFixture struct {
	Op, Level, Size, Before, Index, Offset, Seed, Style, Present int
	Want                                                         string
}

type windowFastProbe struct{ fastGen }

func (s *windowFastProbe) encode(dst *tokens, src []byte) {
	if s.cur >= bufferReset && len(s.hist) == 0 {
		s.cur = maxMatchOffset
	}
	s.addBlock(src)
	dst.n = uint16(len(src))
}

func windowMapDigest(data []int32) uint64 {
	var hash uint64
	for i, n := range data {
		if n == 0 {
			continue
		}
		hash ^= hashBlockWords(blockFNV, []uint32{uint32(i), uint32(n)})
	}
	return hash
}

func windowAdvanced(s *advancedState) string {
	if s == nil {
		return "-"
	}
	return fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d:%d:%d:%d", s.index, s.hashOffset, s.length, s.offset,
		s.chainHead, s.maxInsertIndex, s.literalCounter, windowMapDigest(s.hashHead[:]),
		windowMapDigest(s.hashPrev[:]), hashBlockWords(blockFNV, s.hashMatch[:]))
}

func windowSample(w []byte, last int) []byte {
	out := make([]byte, 0, 136)
	appendRange := func(from, n int) {
		for i := from; i < from+n; i++ {
			var b byte
			if i < len(w) {
				b = w[i]
			}
			out = append(out, b)
		}
	}
	appendRange(0, 96)
	appendRange(max(0, last-8), 8)
	appendRange(32760, 20)
	appendRange(max(0, len(w)-12), 12)
	return out
}

func activeFast(f fastEnc) *fastGen {
	return f.(interface{ getFastGen() *fastGen }).getFastGen()
}

func windowFast(f fastEnc) string {
	if f == nil {
		return "-"
	}
	h := activeFast(f)
	return fmt.Sprintf("%d:%d:%d:%d", h.cur, cap(h.hist), len(h.hist), hashBlockWords(blockFNV, h.hist))
}

func callbackTag(f any, names ...any) int {
	value := reflect.ValueOf(f)
	if value.IsNil() {
		return 0
	}
	for i, w := range names {
		if value.Pointer() == reflect.ValueOf(w).Pointer() {
			return i + 1
		}
	}
	return 99
}

func windowState(d *compressor) string {
	f := callbackTag(d.fill, (*compressor).fillBlock, (*compressor).fillDeflate)
	s := callbackTag(d.step, (*compressor).store, (*compressor).deflateHuff, (*compressor).deflateFast, (*compressor).deflateLazy)
	var err int
	if d.err == blockWriterFailure {
		err = 2
	} else if d.err != nil {
		err = 5
	}
	return strings.Join([]string{
		fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d:%d:%t", d.level, d.good, d.lazy, d.nice, d.chain, f, s, d.blockStart, d.byteAvailable),
		fmt.Sprintf("%d:%d:%t:%d:%d:%d", len(d.window), d.windowEnd, d.sync, err, d.w.logNewTablePenalty,
			hashBlockWords(blockFNV, windowSample(d.window, int(d.windowEnd)))),
		windowFast(d.fast), windowAdvanced(d.state),
		fmt.Sprintf("%d:%d:%d:%d", d.tokens.n, d.tokens.nFilled, d.tokens.litHist[91], d.tokens.tokens[0]),
		viewBlockWriter(d.w, &observedBlockSink{}),
	}, "|")
}

func windowAlter(d *compressor, c compressorWindowFixture) {
	if a := d.state; a != nil {
		a.index, a.hashOffset = int32(c.Index), int32(c.Offset)
		a.length, a.offset, a.chainHead, a.maxInsertIndex, a.literalCounter = 19, 7, -11, 73, 501
		a.hashHead[17], a.hashHead[18] = a.hashOffset+103, a.hashOffset-100000
		a.hashPrev[5], a.hashPrev[6] = a.hashOffset+73, a.hashOffset-5
		a.hashMatch[1] = 79
	}
	d.windowEnd = int32(min(c.Before, len(d.window)))
	for i := range int(d.windowEnd) {
		d.window[i] = blockByte(31, 1, i)
	}
	d.w.bits, d.w.nbits, d.w.nbytes, d.w.prevHeader, d.w.err = 19, 5, 3, 17, blockWriterFailure
	d.w.bytes[1], d.w.wroteHuffman = 88, true
	d.sync, d.err = true, blockWriterFailure
	if d.fast != nil {
		h := activeFast(d.fast)
		h.cur = int32(c.Offset)
		h.hist = nil
		if c.Style%2 == 1 {
			h.hist = append(make([]byte, 0, allocHistory), 97, 98)
		}
	}
	if c.Style%2 == 1 {
		d.tokens.AddLiteral(91)
	}
	d.tokens.nFilled, d.blockStart, d.byteAvailable = 7, int32(c.Style), true
}

func windowPreset(w *Writer, sink *observedBlockSink) string {
	if w.d.w.writer != sink {
		return "changed writer identity"
	}
	if w.dict == nil {
		return windowState(&w.d) + "|nil"
	}
	return fmt.Sprintf("%s|%d:%d", windowState(&w.d), len(w.dict), hashBlockWords(blockFNV, w.dict))
}

func windowObservation(t *testing.T, c compressorWindowFixture) (row string) {
	t.Helper()
	defer func() {
		if recover() != nil {
			row = "panic"
		}
	}()
	sink := &observedBlockSink{}
	var d compressor
	if c.Op == 0 {
		status := "ok"
		if err := d.init(sink, c.Level); err != nil {
			status = err.Error()
		}
		return status + "|" + windowState(&d)
	}
	if c.Op == 1 {
		w, err := NewWriter(sink, c.Level)
		if err != nil {
			if w != nil {
				t.Fatal("invalid NewWriter returned a receiver")
			}
			return err.Error()
		}
		return windowState(&w.d)
	}
	data := blockInputBytes(c.Size, c.Seed, 3)
	if c.Op >= 6 {
		var dict []byte
		if c.Present != 0 {
			dict = data
		}
		w, err := NewWriterDict(sink, c.Level, dict)
		if err != nil {
			if w != nil {
				t.Fatal("invalid NewWriterDict returned a receiver")
			}
			return err.Error()
		}
		if len(dict) > 0 {
			first := dict[0]
			dict[0] ^= 1
			if !bytes.Equal(w.dict, append([]byte{first}, dict[1:]...)) {
				t.Fatal("writer retained caller dictionary storage")
			}
		}
		if c.Op == 7 {
			windowAlter(&w.d, c)
			sink = &observedBlockSink{}
			w.Reset(sink)
		}
		return windowPreset(w, sink)
	}
	if c.Op == 2 {
		d.w = newHuffmanBitWriter(sink)
		if c.Style%2 == 1 {
			d.state = &advancedState{}
		}
	} else {
		d.init(sink, c.Level)
	}
	windowAlter(&d, c)
	switch c.Op {
	case 2:
		d.initDeflate()
		return windowState(&d)
	case 3:
		second := &observedBlockSink{}
		d.reset(second)
		if d.w.writer != second {
			t.Fatal("reset left the previous sink in use")
		}
		return windowState(&d)
	case 4:
		n := d.fillDeflate(data)
		return fmt.Sprintf("%d|%s", n, windowState(&d))
	default:
		if d.fast != nil {
			d.fast = &windowFastProbe{*activeFast(d.fast)}
		}
		d.fillWindow(data)
		return windowState(&d)
	}
}

func TestGoLeanCompressorWindow(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLATE_COMPRESSOR_WINDOW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []compressorWindowFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := windowObservation(t, c); got != c.Want {
			t.Fatalf("row %d op %d level %d size %d before %d index %d offset %d seed %d style %d present %d: Go %q, Lean %q",
				i, c.Op, c.Level, c.Size, c.Before, c.Index, c.Offset, c.Seed, c.Style, c.Present, got, c.Want)
		}
	}
	t.Logf("%d compressor window observations agree", len(cases))
}
