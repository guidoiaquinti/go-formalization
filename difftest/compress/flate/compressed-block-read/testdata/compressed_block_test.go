package flate

import (
	"bytes"
	"encoding/gob"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type compressedBlockFixture struct {
	Bits                                                                                                 uint32
	Width, Offset, Failure, Sticky, Seed, Mode, Final, StepState, CopyLen, CopyDist, Chunk, Rd, Wr, Full int
	Window, Output, Block, Direct                                                                        []byte
	Want                                                                                                 string
}

func blockNumbers[T ~int | ~byte](values ...T) string {
	var out []byte
	for i, v := range values {
		if i != 0 {
			out = append(out, ',')
		}
		out = strconv.AppendInt(out, int64(v), 10)
	}
	return string(out)
}

func changedBlockLengths(values []int, base int) string {
	var out []byte
	for i, v := range values {
		if v == base {
			continue
		}
		if len(out) > 0 {
			out = append(out, ',')
		}
		out = strconv.AppendInt(out, int64(i), 10)
		out = append(out, '=')
		out = strconv.AppendInt(out, int64(v), 10)
	}
	return string(out)
}

func compressedFixture(c compressedBlockFixture, data []byte) (*decompressor, *storedInput) {
	source := &storedInput{left: data, chunk: c.Chunk, failure: io.EOF}
	if c.Failure == 2 {
		source.failure = decodeInputFailure
	}
	f := &decompressor{r: source, b: c.Bits, nb: uint(c.Width), roffset: int64(c.Offset), final: c.Final != 0,
		bits: new([maxNumLit + maxNumDist]int), codebits: new([numCodes]int), step: (*decompressor).huffmanBlock,
		stepState: c.StepState, copyLen: c.CopyLen, copyDist: c.CopyDist, buf: [4]byte{7, 8, 9, 10}, toRead: bytes.Clone(c.Output)}
	f.dict = dictDecoder{hist: bytes.Clone(c.Window), rdPos: c.Rd, wrPos: c.Wr, full: c.Full != 0}
	if c.Sticky != 0 {
		f.err = decodeSticky
	}
	if c.Seed != 0 {
		for i := range f.bits {
			f.bits[i] = 11
		}
		for i := range f.codebits {
			f.codebits[i] = 5
		}
	}
	if c.Mode == 2 || c.Seed != 0 {
		ls := make([]int, 258)
		ls[65], ls[66], ls[256], ls[257] = 2, 2, 2, 2
		f.h1.init(ls)
		f.h2.init([]int{1, 1})
	}
	if c.Mode == 1 {
		f.hl = &fixedHuffmanDecoder
	} else {
		f.hl, f.hd = &f.h1, &f.h2
	}
	return f, source
}

func compressedReceipt(t *testing.T, f *decompressor, source *storedInput, seeded bool) string {
	t.Helper()
	step := 4
	switch reflect.ValueOf(f.step).Pointer() {
	case reflect.ValueOf((*decompressor).nextBlock).Pointer():
		step = 1
	case reflect.ValueOf((*decompressor).copyData).Pointer():
		step = 2
	}
	active := 2
	if f.hl == &fixedHuffmanDecoder && f.hd == nil {
		active = 1
	} else if f.hl != &f.h1 || f.hd != &f.h2 {
		t.Fatal("inconsistent active Huffman pointers")
	}
	lengthBase, codeBase := 0, 0
	if seeded {
		lengthBase, codeBase = 11, 5
	}
	status := 5
	if f.err != io.EOF {
		status = decoderError(f.err)
	}
	if offset, ok := f.err.(CorruptInputError); ok && int64(offset) != f.roffset {
		t.Fatalf("error offset %d differs from cursor %d", offset, f.roffset)
	}
	return strings.Join([]string{
		blockNumbers(int(f.b), int(f.nb), int(f.roffset), status, source.calls, storedBit(f.final), step, f.stepState,
			active, f.copyLen, f.copyDist), blockNumbers(source.left...),
		blockNumbers(f.dict.rdPos, f.dict.wrPos, storedBit(f.dict.full)),
		blockNumbers(f.dict.hist...), blockNumbers(f.toRead...), blockNumbers(f.buf[:]...),
		blockNumbers(f.h1.min, f.h2.min, int(f.h1.linkMask), int(f.h2.linkMask)),
		changedBlockLengths(f.bits[:], lengthBase), changedBlockLengths(f.codebits[:], codeBase),
	}, ";")
}

func TestGoLeanCompressedBlockRead(t *testing.T) {
	fixedHuffmanDecoderInit()
	file, err := os.Open(os.Getenv("GOLEAN_FLATE_COMPRESSED_BLOCK_READ"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c compressedBlockFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d compressed block reader observations", i)
				return
			}
			t.Fatal(err)
		}
		first, r := compressedFixture(c, c.Direct)
		first.huffmanBlock()
		second, s := compressedFixture(c, c.Block)
		second.nextBlock()
		got := []string{compressedReceipt(t, first, r, c.Seed != 0), compressedReceipt(t, second, s, c.Seed != 0)}
		want := strings.Split(c.Want, "|")
		c.Want = ""
		for field, next := range got {
			if next != want[field] {
				t.Fatalf("case %d operation %d %+v: Go got %q, Lean predicted %q", i, field, c, next, want[field])
			}
		}
	}
}
