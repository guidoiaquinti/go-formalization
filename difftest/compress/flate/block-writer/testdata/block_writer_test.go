package flate

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type blockWriterFixture struct {
	Op, Prior, Pattern, Size, Seed, Flags, Penalty, Sink int
	Want                                                 string
}

var blockWriterFailure = errors.New("scripted block writer failure")

type observedBlockSink struct {
	mode   int
	writes [][]byte
}

func (s *observedBlockSink) Write(data []byte) (int, error) {
	s.writes = append(s.writes, bytes.Clone(data))
	if s.mode == 1 || s.mode == 3 && len(s.writes) == 2 {
		return 0, blockWriterFailure
	}
	return len(data), nil
}

func blockByte(seed, pattern, i int) byte {
	switch pattern {
	case 0:
		return byte(seed)
	case 1:
		return byte(seed + i)
	case 2:
		return byte(seed + i%4)
	default:
		return byte((seed + i*199) ^ (i/13*77 + i/251*173))
	}
}

func makeBlockInput(count, seed, pattern int, matches bool, t *tokens) []byte {
	t.nFilled = seed % 40
	data := make([]byte, 0, count)
	for i := range count {
		if matches && i%5 == 4 {
			l := 3 + (seed+i*7)%34
			dist := 1 + (seed+i*11)%len(data)
			t.AddMatch(uint32(l-3), uint32(dist-1))
			for range l {
				data = append(data, data[len(data)-dist])
			}
		} else {
			b := blockByte(seed, pattern, i)
			t.AddLiteral(b)
			data = append(data, b)
		}
	}
	return data
}

func blockInputBytes(n, seed, pattern int) []byte {
	data := make([]byte, n)
	for i := range data {
		data[i] = blockByte(seed, pattern, i)
	}
	return data
}

const blockFNV uint64 = 14695981039346656037

func hashBlockWords[T ~uint8 | ~uint16 | ~uint32 | ~int32](h uint64, words []T) uint64 {
	for _, w := range words {
		h = 1099511628211*h ^ uint64(w)
	}
	return h
}

func viewBlockEncoder(enc *huffmanEncoder) string {
	h := hashBlockWords(blockFNV, enc.codes)
	h = hashBlockWords(h, enc.bitCount[:])
	for _, n := range enc.freqcache {
		h = 1099511628211*h ^ (uint64(n.literal)<<16 | uint64(n.freq))
	}
	return strconv.FormatUint(h, 10)
}

func viewBlockWriter(w *huffmanBitWriter, sink *observedBlockSink) string {
	var err int
	if w.err == blockWriterFailure {
		err = 2
	} else if w.err == InternalError("writeBytes with unfinished bits") {
		err = 3
	} else if w.err != nil {
		err = 4
	}
	stream := blockFNV
	for _, b := range sink.writes {
		stream = 1099511628211*stream ^ uint64(len(b))
		stream = hashBlockWords(stream, b)
	}
	freq := hashBlockWords(blockFNV, w.literalFreq[:])
	freq = hashBlockWords(freq, w.offsetFreq[:])
	freq = hashBlockWords(freq, w.codegenFreq[:])
	freq = hashBlockWords(freq, w.codegen[:])
	return strings.Join([]string{
		fmt.Sprintf("%d:%d:%d:%d:%d:%t", err, w.bits, w.nbits, w.nbytes, w.prevHeader, w.wroteHuffman),
		fmt.Sprintf("%d:%d:%d", len(sink.writes), stream, hashBlockWords(blockFNV, w.bytes[:])),
		viewBlockEncoder(w.literalEncoding), viewBlockEncoder(w.tmpLitEncoding),
		viewBlockEncoder(w.offsetEncoding), viewBlockEncoder(w.codegenEncoding), strconv.FormatUint(freq, 10),
	}, "|")
}

func viewTokens(t *tokens) string {
	receipt := hashBlockWords(blockFNV, t.Slice())
	receipt = hashBlockWords(receipt, t.litHist[:])
	receipt = hashBlockWords(receipt, t.extraHist[:])
	receipt = hashBlockWords(receipt, t.offHist[:])
	return fmt.Sprintf("%d:%d:%d", t.n, t.nFilled, receipt)
}

func observedWriteBlock(test *testing.T, c blockWriterFixture, t *tokens) (row string, w *huffmanBitWriter, sink *observedBlockSink, plain []byte) {
	eof, sync, input, matches := c.Flags&1 != 0, c.Flags&2 != 0, c.Flags&4 != 0, c.Flags&8 != 0
	sink = &observedBlockSink{mode: c.Sink}
	w = newHuffmanBitWriter(sink)
	w.logNewTablePenalty = uint(c.Penalty)
	if c.Sink == 4 {
		w.err = blockWriterFailure
	}
	switch c.Prior {
	case 1:
		plain = makeBlockInput(251, c.Seed%5+65, 2, c.Flags&16 != 0, t)
		w.writeBlockDynamic(t, false, nil, false)
	case 2:
		plain = blockInputBytes(1031, c.Seed%5+65, 2)
		w.writeBlockHuff(false, plain, false)
	}
	before := fmt.Sprintf("%d:%t", w.prevHeader, w.wroteHuffman)
	if c.Op == 2 {
		var data []byte
		if input {
			data = blockInputBytes(c.Size, c.Seed, c.Pattern)
		}
		w.writeBlockHuff(eof, data, sync)
		return before + "|" + viewBlockWriter(w, sink), w, sink, append(plain, data...)
	}
	*t = tokens{}
	data := makeBlockInput(c.Size, c.Seed, c.Pattern, matches, t)
	if c.Op == 3 || c.Op == 4 {
		window := append([]byte{0}, data...)
		index := int32(len(window))
		if c.Size == 0 {
			index = 0
			if !eof && sync {
				index = -1
			}
		}
		start := int32(1)
		if !input {
			start = int32(len(window) + 1)
		}
		d := compressor{w: w, window: window, blockStart: start, sync: sync}
		write := d.writeBlock
		if c.Op == 4 {
			write = d.writeBlockSkip
		}
		err := write(t, index, eof)
		if index <= 0 && !eof {
			if d.blockStart != start || err != nil {
				test.Fatalf("skipped block: start %d, error %v, expected unchanged start %d and nil error", d.blockStart, err, start)
			}
		} else if d.blockStart != index || err != w.err {
			test.Fatalf("written block: start %d, error %v, expected start %d and writer error %v", d.blockStart, err, index, w.err)
		}
		errorCode := 0
		switch {
		case err == blockWriterFailure:
			errorCode = 2
		case err == InternalError("writeBytes with unfinished bits"):
			errorCode = 3
		case err != nil:
			errorCode = 1
		}
		row := fmt.Sprintf("%s|%s|%s|%d:%d", before, viewBlockWriter(w, sink), viewTokens(t), d.blockStart, errorCode)
		return row, w, sink, append(plain, data...)
	}
	plain = append(plain, data...)
	if !input {
		data = nil
	}
	if c.Op == 0 {
		w.writeBlock(t, eof, data)
	} else {
		w.writeBlockDynamic(t, eof, data, sync)
	}
	return before + "|" + viewBlockWriter(w, sink) + "|" + viewTokens(t), w, sink, plain
}

func TestGoLeanBlockWriter(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLATE_BLOCK_WRITER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []blockWriterFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	var tokens tokens
	var counts [4]int
	for i, c := range cases {
		tokens.Reset()
		got, w, sink, plain := observedWriteBlock(t, c, &tokens)
		if got != c.Want {
			t.Fatalf("row %d op %d prior %d pattern %d size %d seed %d flags %d penalty %d sink %d: Go %q, Lean %q",
				i, c.Op, c.Prior, c.Pattern, c.Size, c.Seed, c.Flags, c.Penalty, c.Sink, got, c.Want)
		}
		if w.err != nil {
			continue
		}
		// The compressor always finalizes Huffman-only output with a
		// separate EOF block. The synthetic direct-call cases also
		// exercise eof=true while an earlier nonfinal block is open.
		skipHuffman := c.Op == 4 && c.Flags&4 != 0 && c.Flags&8 == 0 && c.Size >= 64
		if c.Flags&1 == 0 || (c.Op == 2 || skipHuffman) && c.Prior != 0 {
			w.writeStoredHeader(0, true)
		}
		w.flush()
		if w.err != nil {
			continue
		}
		encoded := bytes.Join(sink.writes, nil)
		r := NewReader(bytes.NewReader(encoded))
		data, err := io.ReadAll(r)
		if err != nil || !bytes.Equal(data, plain) {
			t.Fatalf("row %d op %d prior %d flags %d block round trip: %d bytes, wanted %d, error %v",
				i, c.Op, c.Prior, c.Flags, len(data), len(plain), err)
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		counts[(encoded[0]>>1)&3]++
	}
	if counts[0] == 0 || counts[1] == 0 || counts[2] == 0 {
		t.Fatalf("missing output block format: %v", counts)
	}
	t.Logf("%d block writer observations agree. Completed streams by first block type: %v", len(cases), counts)
}
