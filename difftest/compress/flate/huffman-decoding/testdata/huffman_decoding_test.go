package flate

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type huffmanDecodeFixture struct {
	Fixed                                bool
	Mode, Failure, Width, Offset, Sticky int
	Bits                                 uint32
	Lengths, Pending                     []int
	Want                                 string
}

func decoderSparse(table []uint32) string {
	var output []byte
	for i, chunk := range table {
		if chunk == 0 {
			continue
		}
		if len(output) > 0 {
			output = append(output, ',')
		}
		output = strconv.AppendInt(output, int64(i), 10)
		output = append(output, '=')
		output = strconv.AppendUint(output, uint64(chunk), 10)
	}
	return string(output)
}

func decoderTable(h *huffmanDecoder) string {
	links := make([]string, 0, len(h.links))
	for _, link := range h.links {
		links = append(links, strconv.Itoa(len(link))+","+decoderSparse(link))
	}
	return fmt.Sprintf("%d,%d;%s;%s", h.min, h.linkMask, decoderSparse(h.chunks[:]), strings.Join(links, ":"))
}

var decodeInputFailure = errors.New("sample reader error")
var decodeSticky = errors.New("sample previous error")

type huffmanInput struct {
	bytes.Reader
	attempts int
	failure  error
}

func (in *huffmanInput) ReadByte() (byte, error) {
	in.attempts++
	b, err := in.Reader.ReadByte()
	if err == io.EOF {
		return 0, in.failure
	}
	return b, err
}

func decoderFixtureReader(c huffmanDecodeFixture) (decompressor, *huffmanInput) {
	raw := make([]byte, len(c.Pending))
	for i, b := range c.Pending {
		raw[i] = byte(b)
	}
	in := &huffmanInput{failure: io.EOF}
	in.Reset(raw)
	if c.Failure == 2 {
		in.failure = decodeInputFailure
	}
	f := decompressor{r: in, b: c.Bits, nb: uint(c.Width), roffset: int64(c.Offset)}
	if c.Sticky != 0 {
		f.err = decodeSticky
	}
	return f, in
}

func decoderError(err error) int {
	switch err {
	case nil:
		return 0
	case io.ErrUnexpectedEOF:
		return 1
	case decodeInputFailure:
		return 2
	case decodeSticky:
		return 4
	default:
		if _, ok := err.(CorruptInputError); ok {
			return 3
		}
		panic(err)
	}
}

func decoderRead(f *decompressor, in *huffmanInput, code int, err error, c huffmanDecodeFixture) string {
	if offset, ok := err.(CorruptInputError); ok && int64(offset) != f.roffset {
		panic("corrupt offset mismatch")
	}
	var data []string
	for _, value := range c.Pending[len(c.Pending)-in.Len():] {
		data = append(data, strconv.Itoa(value))
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d;%s", decoderError(err), code, f.b, f.nb, f.roffset,
		decoderError(f.err), in.attempts, strings.Join(data, ","))
}

func checkCanonicalSymbol(t *testing.T, c huffmanDecodeFixture, code int, width uint) {
	t.Helper()
	ids := make([]int, 0, len(c.Lengths))
	for i, n := range c.Lengths {
		if n != 0 {
			ids = append(ids, i)
		}
	}
	slices.SortFunc(ids, func(a, b int) int {
		if v := c.Lengths[a] - c.Lengths[b]; v != 0 {
			return v
		}
		return a - b
	})
	var sequence = uint64(c.Bits)
	for i, v := range c.Pending {
		sequence |= uint64(v) << (c.Width + 8*i)
	}
	var previous, current int
	for _, id := range ids {
		length := c.Lengths[id]
		current <<= length - previous
		reversed := bits.Reverse16(uint16(current)) >> (16 - length)
		if sequence&(1<<length-1) == uint64(reversed) {
			if id != code || length != int(width) {
				t.Fatalf("canonical bit prefix gave symbol %d/%d, got %d/%d", id, length, code, width)
			}
			return
		}
		previous = length
		current++
	}
	t.Fatal("native success without a canonical prefix")
}

func decoderTrace(t *testing.T, c huffmanDecodeFixture) []string {
	t.Helper()
	if c.Fixed {
		fixedHuffmanDecoderInit()
		first := decoderTable(&fixedHuffmanDecoder)
		fixedHuffmanDecoderInit()
		return []string{first, decoderTable(&fixedHuffmanDecoder)}
	}
	var d huffmanDecoder
	if c.Mode != 0 {
		d.chunks[1], d.chunks[511] = 71, 195
		d.links = [][]uint32{{171, 172}}
		d.linkMask = 1
		if c.Mode == 1 {
			d.min = 7
		}
	}
	valid := d.init(c.Lengths)
	var active huffmanDecoder
	if c.Mode == 0 {
		active = d
	} else {
		active.init(c.Lengths)
	}
	f, in := decoderFixtureReader(c)
	one := f.moreBits()
	oneRead := decoderRead(&f, in, 0, one, c)
	f, in = decoderFixtureReader(c)
	code, err := f.huffSym(&active)
	if err == nil {
		width := uint(c.Width) + uint(8*(len(c.Pending)-in.Len())) - f.nb
		checkCanonicalSymbol(t, c, code, width)
	}
	return []string{strconv.FormatBool(valid) + ";" + decoderTable(&d), oneRead, decoderRead(&f, in, code, err, c)}
}

func TestGoLeanHuffmanDecoding(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HUFFMAN_DECODING"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c huffmanDecodeFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d native Huffman decoding fixtures", i)
				return
			}
			t.Fatal(err)
		}
		got, want := decoderTrace(t, c), strings.Split(c.Want, "|")
		c.Want = ""
		for part, value := range got {
			if value != want[part] {
				t.Fatalf("case %d operation %d %+v: Go got %q, Lean predicted %q", i, part, c, value, want[part])
			}
		}
	}
}
