package flate

import (
	"encoding/gob"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type huffmanHeaderFixture struct {
	Prior, Failure, Width, Offset, Sticky int
	Bits                                  uint32
	Pending                               []byte
	Lengths                               []int
	Want                                  string
}

func headerNumbers[T ~int | ~byte](values ...T) string {
	var raw []byte
	for i, v := range values {
		if i != 0 {
			raw = append(raw, ',')
		}
		raw = strconv.AppendInt(raw, int64(v), 10)
	}
	return string(raw)
}

func huffmanHeaderTrace(t *testing.T, c huffmanHeaderFixture) []string {
	t.Helper()
	in := &huffmanInput{failure: io.EOF}
	in.Reset(c.Pending)
	if c.Failure == 2 {
		in.failure = decodeInputFailure
	}
	f := decompressor{r: in, b: c.Bits, nb: uint(c.Width), roffset: int64(c.Offset),
		bits: new([maxNumLit + maxNumDist]int), codebits: new([numCodes]int)}
	if c.Sticky != 0 {
		f.err = decodeSticky
	}
	for i := range f.bits {
		f.bits[i] = 11
	}
	for i := range f.codebits {
		f.codebits[i] = 5
	}
	if c.Prior != 0 {
		f.h1.init([]int{1, 1})
		f.h2.init([]int{1, 1})
	}
	err := f.readHuffman()
	if offset, ok := err.(CorruptInputError); ok && int64(offset) != f.roffset {
		t.Fatalf("returned offset %d, reader reached %d", offset, f.roffset)
	}
	if c.Lengths != nil && (err != nil || !slices.Equal(c.Lengths, f.bits[:len(c.Lengths)])) {
		t.Fatalf("independently packed header returned %v or unexpected lengths", err)
	}
	status := 0
	if _, ok := err.(InternalError); ok {
		status = 5
	} else {
		status = decoderError(err)
	}
	return []string{
		headerNumbers(status, int(f.b), int(f.nb), int(f.roffset), decoderError(f.err), in.attempts),
		headerNumbers(c.Pending[len(c.Pending)-in.Len():]...), headerNumbers(f.bits[:]...),
		headerNumbers(f.codebits[:]...), decoderTable(&f.h1), decoderTable(&f.h2),
	}
}

func TestGoLeanHuffmanHeader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FLATE_HUFFMAN_HEADER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c huffmanHeaderFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d native dynamic header observations", i)
				return
			}
			t.Fatal(err)
		}
		got, want := huffmanHeaderTrace(t, c), strings.Split(c.Want, "|")
		c.Want = ""
		for part, value := range got {
			if value != want[part] {
				t.Fatalf("case %d field %d, width %d initial bits 0x%x: Go got %q, Lean predicted %q",
					i, part, c.Width, c.Bits, value, want[part])
			}
		}
	}
}
